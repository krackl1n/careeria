package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"time"

	"github.com/google/uuid"
)

const assessmentTemplates = "careeria.assessment.v1.AssessmentTemplateService"
const assessmentSessions = "careeria.assessment.v1.SessionExecutionService"

func scenarioAssessment() {
	owner := fixture["owner"]
	company := text(domainState, "hiring_company")
	var template, revision object
	scenarioCheck("assessment", "T01", "Создание шаблона и первой редакции, повтор запроса и проверка доступа", func() {
		input := object{"company_id": company, "title": "Assessment audit", "create_request_id": uuid.NewString()}
		result := scenarioRPC(assessmentTemplates, "CreateTemplate", input, owner)
		template = field(result, "template")
		revision = field(result, "revision")
		again := scenarioRPC(assessmentTemplates, "CreateTemplate", input, owner)
		scenarioAssert(nested(again, "template.id") == template["id"] && nested(again, "revision.id") == revision["id"], "повтор создал новый шаблон")
		scenarioRPC(assessmentTemplates, "GetTemplate", object{"template_id": template["id"]}, fixture["outsider"], 404)
		list := scenarioRPC(assessmentTemplates, "ListCompanyTemplates", object{"company_id": company}, owner)
		scenarioAssert(len(scenarioArray(list, "templates")) == 1, "неверный список шаблонов")
	})
	var fileID, taskID string
	scenarioCheck("assessment", "T02", "Обновление с проверкой версии, вторая редакция, пагинация и загрузка закрытого ZIP через File, SeaweedFS и ClamAV", func() {
		edit := object{"template_id": template["id"], "title": "Live coding", "expected_version": template["version"]}
		renamed := field(scenarioRPC(assessmentTemplates, "UpdateTemplate", edit, owner), "template")
		scenarioRPC(assessmentTemplates, "UpdateTemplate", edit, owner, 409)
		draft := scenarioRPC(assessmentTemplates, "CreateRevision", object{"template_id": template["id"], "create_request_id": uuid.NewString(), "expected_template_version": renamed["version"]}, owner)
		revision = field(draft, "revision")
		page := scenarioRPC(assessmentTemplates, "ListRevisions", object{"template_id": template["id"], "page_size": 1}, owner)
		next := scenarioRPC(assessmentTemplates, "ListRevisions", object{"template_id": template["id"], "page_token": text(page, "next_page_token")}, owner)
		scenarioAssert(len(scenarioArray(next, "revisions")) == 1, "ошибка пагинации редакций")
		var data bytes.Buffer
		archive := zip.NewWriter(&data)
		file, err := archive.Create("cases.json")
		must(err)
		_, err = file.Write([]byte(`[{"input":"1","output":"1"}]`))
		must(err)
		must(archive.Close())
		suite := scenarioUploadResource("assessment", "assessment_test_suite", "assessment_revision", text(revision, "id"), owner, "suite.zip", data.Bytes())
		scenarioAssert(nested(suite, "file.state") == "FILE_STATE_READY", "архив тестов не прошёл проверку")
		fileID = text(field(suite, "file"), "id")
		taskID = uuid.NewString()
		config := object{"assessment_type": "ASSESSMENT_TYPE_LIVE_CODING", "time_limit_minutes": 10, "passing_threshold_basis_points": 6000,
			"scoring_policy": object{"algorithm_version": "v1", "live_coding_rubric": object{"criteria": []object{{"key": "quality", "title": "Quality", "weight_basis_points": 10000}}}}}
		task := object{"id": taskID, "title": "Go", "instructions": "Return the input", "max_score_hundredths": "100", "allowed_languages": []string{"go"}, "test_suite_file_id": fileID}
		updated := scenarioRPC(assessmentTemplates, "UpdateRevision", object{"template_id": template["id"], "revision_id": revision["id"], "expected_version": revision["version"], "configuration": config, "tasks": []object{task}}, owner)
		revision = field(updated, "revision")
		got := scenarioRPC(assessmentTemplates, "GetRevision", object{"template_id": template["id"], "revision_id": revision["id"]}, owner)
		scenarioAssert(nested(got, "revision.version") == revision["version"] && len(scenarioArray(field(got, "revision"), "tasks")) == 1, "редакция не сохранена")
	})
	scenarioCheck("assessment", "S02", "Список назначений кандидата через Candidate и OpenFGA", func() {
		scenarioRPC(assessmentSessions, "GetMyAssignedAssessments", object{"page_size": 10}, owner)
	})
	if scenario("assessment", "T02").Status != "PASS" {
		return
	}
	publish := object{"template_id": template["id"], "revision_id": revision["id"], "expected_version": revision["version"]}
	fixtureRunner := os.Getenv("ASSESSMENT_AUDIT_RUNNER") == "fixture"
	if !fixtureRunner && env["RUNNER_GRPC_TARGET"] == "" && os.Getenv("RUNNER_GRPC_TARGET") == "" {
		for _, s := range scenarios {
			if s.Service == "assessment" && s.Status == "NOT_CHECKED" {
				scenarioNote("assessment", s.ID, "BLOCKED", "Нужна опубликованная редакция с доступным Sandbox Runner")
			}
		}
		scenarioCheck("assessment", "T03", "Проверена обработка недоступности Sandbox Runner", func() {
			scenarioRPC(assessmentTemplates, "PublishRevision", publish, owner, 503)
			got := scenarioRPC(assessmentTemplates, "GetRevision", object{"template_id": template["id"], "revision_id": revision["id"]}, owner)
			scenarioAssert(nested(got, "revision.status") == "REVISION_STATUS_DRAFT", "ошибка публикации изменила статус")
		})
		if scenario("assessment", "T03").Status == "PASS" {
			scenarioNote("assessment", "T03", "BLOCKED", "Без Sandbox Runner публикация возвращает 503, редакция остаётся черновиком")
		}
		return
	}
	scenarioCheck("assessment", "T03", "Публикация редакции с привязкой комплекта тестов", func() {
		published := scenarioRPC(assessmentTemplates, "PublishRevision", publish, owner)
		scenarioAssert(nested(published, "revision.status") == "REVISION_STATUS_PUBLISHED", "редакция не опубликована")
	})
	if scenario("assessment", "T03").Status == "PASS" {
		scenarioAssessmentSession(text(revision, "id"), taskID, fileID, fixtureRunner)
	}
}

func scenarioAssessmentSession(revisionID, taskID, fileID string, fixtureRunner bool) {
	owner, reviewer := fixture["owner"], fixture["peer"]
	var session object
	assign := func(until string) object {
		req := object{"create_request_id": uuid.NewString(), "revision_id": revisionID, "candidate_id": domainState["candidate"], "application_id": domainState["application"], "valid_until": until, "reviewer_identity_ids": []string{reviewer}}
		r := scenarioRPC(assessmentSessions, "AssignAssessment", req, owner)
		id := text(field(r, "session"), "id")
		grant("assessment_session", id)
		grantActor("assessment_session", id, reviewer, "review_session")
		return field(r, "session")
	}
	scenarioCheck("assessment", "S01", "Назначение на реальный отклик, проверка Hiring, Vacancy и Identity", func() {
		session = assign(auditFuture(2))
		scenarioAssert(session["status"] == "SESSION_STATUS_SCHEDULED", "сессия не SCHEDULED")
	})
	if session == nil {
		return
	}
	id := text(session, "id")
	query := object{"session_id": id}
	scenarioCheck("assessment", "S02", "Новое назначение найдено в списке кандидата", func() {
		list := scenarioRPC(assessmentSessions, "GetMyAssignedAssessments", object{"page_size": 10}, owner)
		for _, item := range scenarioArray(list, "assessments") {
			if nested(scenarioObject(item), "session.id") == id {
				return
			}
		}
		panic("нет нового назначения")
	})
	scenarioCheck("assessment", "S04", "До старта задания скрыты, чужая сессия недоступна", func() {
		details := scenarioRPC(assessmentSessions, "GetSessionDetails", query, owner)
		scenarioAssert(len(scenarioArray(details, "tasks")) == 0, "задания видны до старта")
		scenarioRPC(assessmentSessions, "GetSessionDetails", query, fixture["outsider"], 404)
	})
	scenarioCheck("assessment", "S03", "Старт сессии с выдачей заданий без закрытого архива", func() {
		started := scenarioRPC(assessmentSessions, "StartSession", object{"session_id": id, "expected_version": session["version"]}, owner)
		session = field(started, "session")
		scenarioAssert(len(scenarioArray(started, "tasks")) == 1 && scenarioObject(scenarioArray(started, "tasks")[0])["test_suite_file_id"] == nil, "некорректная выдача задания")
	})
	scenarioCheck("assessment", "S07", "Комната LiveKit создана, получен токен участника", func() {
		access := field(scenarioRPC(assessmentSessions, "InitializeLiveCoding", query, owner), "access")
		room := text(access, "room_name")
		scenarioAssert(scenarioLiveKitRoomExists(room), "комната не создана")
		scenarioLiveKitToken(text(access, "participant_token"), room, owner)
	})
	var submission string
	var version any
	scenarioCheck("assessment", "S05", "Повтор отправки возвращает ту же попытку", func() {
		input := object{"session_id": id, "task_id": taskID, "language": "go", "source_code": "package main\nimport \"fmt\"\nfunc main(){var x int;fmt.Scan(&x);fmt.Println(x)}", "create_request_id": uuid.NewString(), "expected_session_version": session["version"]}
		submitted := scenarioRPC(assessmentSessions, "SubmitTaskSolution", input, owner)
		submission = text(field(submitted, "submission"), "id")
		version = submitted["session_version"]
		replay := scenarioRPC(assessmentSessions, "SubmitTaskSolution", input, owner)
		scenarioAssert(nested(replay, "submission.id") == submission, "повтор создал новую попытку")
	})
	scenarioCheck("assessment", "S08", "Завершение сессии до оценки", func() {
		finalized := scenarioRPC(assessmentSessions, "FinalizeSession", object{"session_id": id, "expected_version": version}, owner)
		session = field(finalized, "session")
		version = session["version"]
		scenarioAssert(session["status"] == "SESSION_STATUS_SUBMITTED", "сессия не SUBMITTED")
	})
	scenarioCheck("assessment", "S06", "Запрос статуса попытки до получения результата", func() {
		for n := 0; n < 40; n++ {
			result := scenarioRPC(assessmentSessions, "PollSubmissionResult", object{"session_id": id, "submission_id": submission}, owner)
			if nested(result, "submission.status") == "SUBMISSION_STATUS_PASSED" {
				return
			}
			time.Sleep(time.Second)
		}
		panic("нет подтверждения результата проверки")
	})
	if scenario("assessment", "S06").Status == "PASS" {
		scenarioNote("assessment", "S13", "PASS", "Обработчики отправки и запроса статуса завершили проверку попытки из S06")
	}
	scenarioCheck("assessment", "S09", "Оценка от назначенного рецензента", func() {
		manual := scenarioRPC(assessmentSessions, "SubmitManualReview", object{"session_id": id, "expected_session_version": version, "create_request_id": uuid.NewString(), "scores": []object{{"criterion_key": "quality", "score_basis_points": 8250}}}, reviewer)
		version = manual["session_version"]
		scenarioAssert(nested(manual, "review.reviewer_identity_id") == reviewer, "неверный рецензент")
	})
	scenarioCheck("assessment", "S10", "Подсчёт результата по рубрике v1", func() {
		scored := scenarioRPC(assessmentSessions, "CalculateSessionScore", object{"session_id": id, "expected_version": version}, owner)
		scenarioAssert(nested(scored, "session.result.score_basis_points") == float64(8250), "неверный балл")
	})
	scenarioCheck("assessment", "S11", "Чтение отчёта, постороннему доступ закрыт", func() {
		report := scenarioRPC(assessmentSessions, "GetAssessmentReport", query, owner)
		scenarioAssert(nested(report, "report.session.id") == id, "неверная сессия в отчёте")
		raw, err := json.Marshal(report)
		must(err)
		scenarioAssert(!bytes.Contains(raw, []byte(fileID)) && !bytes.Contains(raw, []byte("func main()")), "отчёт содержит закрытые данные")
		scenarioRPC(assessmentSessions, "GetAssessmentReport", query, fixture["outsider"], 404)
	})
	scenarioCheck("assessment", "S12", "Фоновое истечение срока старта второго назначения", func() {
		second := assign(time.Now().Add(4 * time.Second).UTC().Format(time.RFC3339))
		for n := 0; n < 16; n++ {
			got := scenarioRPC(assessmentSessions, "GetSessionDetails", object{"session_id": second["id"]}, owner)
			if nested(got, "session.status") == "SESSION_STATUS_EXPIRED" {
				return
			}
			time.Sleep(time.Second)
		}
		panic("назначение не истекло")
	})
	if fixtureRunner {
		for _, code := range []string{"T03", "S06", "S13"} {
			s := scenario("assessment", code)
			if s.Status == "PASS" {
				s.Status = "PARTIAL"
				s.Note += ". Использован тестовый gRPC Runner без исполнения исходного кода"
			}
		}
	}
}
