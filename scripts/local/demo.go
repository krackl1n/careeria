package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

type demoUser struct{ ID, Candidate, Name string }
type employer struct{ name, product, city string }
type position struct {
	title, tools, work string
	salary, years      int
}

var employers = []employer{
	{"Меридиан", "сервис маршрутизации городских доставок", "Казань"},
	{"Ясный счёт", "платформу расчётов для малого бизнеса", "Москва"},
	{"Листва", "библиотеку интерактивных курсов", "Санкт-Петербург"},
	{"Пульс города", "систему мониторинга общественного транспорта", "Екатеринбург"},
	{"Тёплый свет", "маркетплейс товаров для дома", "Новосибирск"},
	{"Орбита данных", "облачную платформу для инженерных команд", "Москва"},
	{"Мастерская речи", "инструменты распознавания речи и субтитров", "Нижний Новгород"},
	{"Волна", "приложение для путешествий по России", "Самара"},
}
var positions = []position{
	{"Backend-разработчик Go", "Go PostgreSQL Kafka Docker", "Проектировать API, ускорять обработку событий и разбирать сложные запросы к базе.", 220, 3},
	{"Frontend-разработчик React", "React TypeScript CSS Playwright", "Развивать интерфейс личного кабинета, поддерживать библиотеку компонентов и доступность.", 195, 2},
	{"Инженер автоматизации тестирования", "Python Pytest SQL CI", "Писать интеграционные тесты, воспроизводить ошибки пользователей и улучшать сборку.", 150, 2},
	{"Продуктовый дизайнер", "Figma UX UI", "Проводить интервью, изучать пользовательские пути и проверять прототипы на мобильных устройствах.", 165, 3},
	{"Стажёр аналитики данных", "SQL Python Excel", "Проверять качество данных и собирать еженедельные отчёты вместе с наставником.", 65, 0},
	{"Senior Java-разработчик", "Java Spring Redis Kafka", "Разделять монолит на сервисы и отвечать за устойчивость транзакций при сбоях.", 295, 5},
	{"Инженер инфраструктуры", "Linux Kubernetes Terraform Prometheus", "Поддерживать кластеры, сокращать время восстановления и автоматизировать развёртывание.", 245, 4},
	{"Младший разработчик Python", "Python Django SQL Git", "Поддерживать внутренние инструменты и добавлять новые способы импорта данных.", 110, 1},
	{"Менеджер продукта", "Discovery SQL Scrum", "Изучать запросы клиентов, планировать эксперименты и отслеживать удержание пользователей.", 215, 3},
	{"Android-разработчик", "Kotlin Compose Android", "Развивать мобильный клиент с поддержкой офлайн-режима и фоновой синхронизации.", 210, 3},
	{"Ведущий инженер данных", "Spark Airflow ClickHouse Python", "Разрабатывать витрины данных, планировать нагрузку и наставлять инженеров.", 315, 6},
	{"Системный аналитик", "BPMN UML SQL REST", "Описывать требования, согласовывать контракты интеграций и сопровождать запуск.", 175, 2},
}

func demoKey(key string) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("careeria-demo-v1/"+key)).String()
}
func allow(actor, kind, id string, perms ...string) {
	for _, p := range perms {
		grantActor(kind, id, actor, p)
	}
}
func demoSkills(job position, profile bool) []object {
	var out []object
	for _, name := range strings.Fields(job.tools) {
		s := object{"skill_key": strings.ToLower(name), "display_name": name}
		if profile {
			s["self_assessed_level"] = "SKILL_LEVEL_ADVANCED"
		}
		out = append(out, s)
	}
	return out
}
func seedProfile(u demoUser, job position, city string) {
	const service = "careeria.candidate.v1.CandidateProfileService"
	current := func() object {
		return field(rpc("careeria.candidate.v1.CandidateQueryService", "GetMyProfile", object{}, u.ID), "profile")
	}
	own := current()
	p := field(own, "profile")
	if field(p, "details")["headline"] == nil {
		rpc(service, "UpdateProfile", object{"candidate_id": u.Candidate, "expected_version": p["version"], "update_mask": "headline,about,location", "details": object{"headline": job.title, "location": city, "about": "Работаю с " + strings.Join(strings.Fields(job.tools), ", ") + ". Ищу команду с регулярными релизами и совместным разбором решений."}}, u.ID)
	}
	own = current()
	if field(own, "skills")["skills"] == nil {
		rpc(service, "SetSkills", object{"candidate_id": u.Candidate, "expected_profile_version": field(own, "profile")["version"], "expected_version": field(own, "skills")["version"], "skills": demoSkills(job, true)}, u.ID)
	}
	p = field(current(), "profile")
	if p["search_status"] == "JOB_SEARCH_STATUS_NOT_LOOKING" {
		p = field(rpc(service, "ChangeJobSearchStatus", object{"candidate_id": u.Candidate, "expected_version": p["version"], "search_status": "JOB_SEARCH_STATUS_OPEN_TO_WORK"}, u.ID), "profile")
	}
	if p["visibility"] == "PROFILE_VISIBILITY_PRIVATE" {
		rpc(service, "ChangeVisibility", object{"candidate_id": u.Candidate, "expected_version": p["version"], "visibility": "PROFILE_VISIBILITY_RECRUITERS", "contact_visibility": "CONTACT_VISIBILITY_HIDDEN"}, u.ID)
	}
	allow(u.ID, "candidate", u.Candidate, "apply")
}
func seedCompany(owner string, e employer) string {
	const service = "careeria.company.v1.CompanyService"
	allow(owner, "platform", "careeria", "create_company", "search_candidates", "create_direct_conversation", "read_conversation", "send_message")
	c := field(rpc(service, "CreateCompany", object{"create_request_id": demoKey(owner + "/company"), "details": object{"name": e.name, "description": "Разрабатываем " + e.product + ". Основная команда работает в городе " + e.city + "."}}, owner), "company")
	id := text(c, "id")
	allow(owner, "company", id, "can_create_vacancy", "can_view_vacancies", "create_template", "manage_template", "view_template", "view_revision", "assign_assessment")
	return id
}
func seedVacancy(owner, cid string, e employer, job position, i int) string {
	const service = "careeria.vacancy.v1.VacancyService"
	min := job.salary + i%7*5
	employment := "EMPLOYMENT_TYPE_FULL_TIME"
	if job.years == 0 {
		employment = "EMPLOYMENT_TYPE_INTERNSHIP"
	}
	details := object{"title": job.title, "description": "Команда «" + e.name + "» развивает " + e.product + ".\n\n" + job.work + "\n\nНа старте поможем разобраться в продукте и подобрать первую задачу. Предлагаем гибкое начало дня, обучение за счёт компании и ДМС.", "work_format": []string{"WORK_FORMAT_REMOTE", "WORK_FORMAT_HYBRID", "WORK_FORMAT_OFFICE"}[i%3], "location": e.city, "employment_type": employment, "required_experience": fmt.Sprint(job.years), "skills": demoSkills(job, false), "compensation": object{"minimum": fmt.Sprint(min * 1000), "maximum": fmt.Sprint((min + 45 + i%4*10) * 1000), "currency": "RUB", "period": "COMPENSATION_PERIOD_MONTH", "tax_basis": "TAX_BASIS_NET"}}
	r := rpc(service, "CreateDraftVacancy", object{"create_request_id": demoKey(cid + "/" + job.title), "company_id": cid, "details": details}, owner)
	vid := text(r, "vacancy_id")
	allow(owner, "vacancy", vid, "can_view", "can_edit", "can_publish", "can_close", "can_archive", "can_restore")
	current := field(field(rpc("careeria.vacancy.v1.VacancyQueryService", "GetVacancyByID", object{"vacancy_id": vid, "view": "VACANCY_VIEW_COMPANY"}, owner), "vacancy"), "company_vacancy")
	if nested(current, "card.details.specialization") == nil {
		spec := "SOFTWARE_DEV"
		switch job.title {
		case "Инженер автоматизации тестирования":
			spec = "QA"
		case "Продуктовый дизайнер":
			spec = "DESIGN_UX"
		case "Менеджер продукта":
			spec = "MANAGEMENT"
		case "Стажёр аналитики данных", "Системный аналитик", "Ведущий инженер данных":
			spec = "ANALYTICS"
		}
		level := []string{"INTERN", "JUNIOR", "MIDDLE", "MIDDLE", "SENIOR", "SENIOR", "LEAD"}[job.years]
		update := rpc(service, "UpdateVacancyDetails", object{"vacancy_id": vid, "expected_version": current["version"], "update_mask": "seniority,specialization", "seniority": "SENIORITY_LEVEL_" + level, "specialization": spec}, owner)
		current["version"] = update["version"]
	}
	if e.name == "Меридиан" && job.title == "Backend-разработчик Go" {
		const earlier = `<blockquote><p><strong>Команда городских доставок</strong></p><p>Помогите курьерам выбирать короткие маршруты, а покупателям узнавать точное время доставки.</p></blockquote>
<h2>Чем предстоит заниматься</h2>
<ul><li><p>Проектировать API для расчёта маршрутов и отслеживания заказов.</p></li><li><p>Искать причины задержек по метрикам и трассировкам.</p></li><li><p>Вместе с аналитиком проверять, как изменения влияют на время в пути.</p></li></ul>
<h2>Что важно для команды</h2><p>Вы пишете на <strong>Go</strong>, читаете планы запросов PostgreSQL и умеете объяснить, что произойдёт при повторной доставке события в Kafka.</p>
<h2>Как мы работаем</h2><p>В первые две недели с вами будет работать наставник. Первая задача — разобраться, почему курьер иногда получает два уведомления об одном заказе.</p>
<hr><h3>Как проходит отбор</h3><ol><li><p>Знакомство с рекрутером, 20 минут.</p></li><li><p>Совместное решение задачи с инженером, 60 минут.</p></li><li><p>Встреча с руководителем команды, 30 минут.</p></li></ol>`
		description := nested(current, "card.details.description")
		if description == details["description"] || description == earlier || fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(description)))) == "af2298c95777dfe753de1732705e64c597746713cd919ef6dc3f95ec691dbe71" {
			html, err := os.ReadFile("/demo/job-template.html")
			must(err)
			update := rpc(service, "UpdateVacancyDetails", object{"vacancy_id": vid, "expected_version": current["version"], "update_mask": "description", "description": strings.TrimSpace(string(html))}, owner)
			current["version"] = update["version"]
		}
	}
	if current["status"] == "VACANCY_STATUS_DRAFT" {
		rpc(service, "PublishVacancy", object{"vacancy_id": vid, "expected_version": current["version"]}, owner)
	}
	return vid
}
func seedApplication(owner, vid string, u demoUser, stage int) string {
	const service = "careeria.hiring.v1.ApplicationService"
	allow(u.ID, "vacancy", vid, "apply")
	allow(owner, "candidate", u.Candidate, "view_candidate_profile")
	existing := rpc(service, "ListApplications", object{"candidate_id": u.Candidate}, u.ID)
	var id string
	for _, v := range scenarioArray(existing, "applications") {
		row := scenarioObject(v)
		if row["vacancy_id"] == vid {
			id = text(row, "id")
		}
	}
	if id == "" {
		r := rpc(service, "ApplyVacancy", object{"vacancy_id": vid, "candidate_id": u.Candidate}, u.ID)
		id = text(r, "application_id")
	}
	allow(u.ID, "application", id, "view_application", "withdraw_application", "respond_offer", "view_offer")
	allow(owner, "application", id, "view_application", "manage_application", "manage_interview", "manage_offer", "view_offer")
	for j, next := range []string{"SCREENING", "INTERVIEW"} {
		if j >= stage {
			break
		}
		current := field(rpc(service, "GetApplication", object{"application_id": id}, owner), "application")
		if current["current_stage"] != []string{"PIPELINE_STAGE_APPLIED", "PIPELINE_STAGE_SCREENING"}[j] {
			continue
		}
		rpc(service, "ChangeStage", object{"application_id": id, "expected_version": current["version"], "stage": "PIPELINE_STAGE_" + next, "reason": "Отбор на вакансию"}, owner)
	}
	return id
}
func seedChat(owner string, u demoUser, title string) {
	allow(u.ID, "platform", "careeria", "read_conversation", "send_message")
	c := field(rpc("careeria.communication.v1.ConversationService", "CreateDirectConversation", object{"operation_id": demoKey(owner + u.ID), "peer_identity_id": u.ID}, owner), "conversation")
	rpc("careeria.communication.v1.MessagingService", "SendMessage", object{"conversation_id": c["id"], "expected_conversation_version": c["version"], "operation_id": demoKey(owner + u.ID + "/welcome"), "content": "Здравствуйте, " + strings.Fields(u.Name)[0] + "! Получили ваш отклик на вакансию «" + title + "». В какой день удобно обсудить проект?"}, owner)
}
func seedDemo() {
	env = map[string]string{}
	for _, key := range []string{"OPENFGA_STORE_ID", "OPENFGA_AUTHORIZATION_MODEL_ID", "SERVICE_IDENTITIES"} {
		env[key] = os.Getenv(key)
		if env[key] == "" {
			panic("missing " + key)
		}
	}
	raw, err := os.ReadFile("/demo/users.json")
	must(err)
	var users []demoUser
	must(json.Unmarshal(raw, &users))
	people := users[len(employers):]
	for i, u := range people {
		seedProfile(u, positions[i%len(positions)], employers[i%len(employers)].city)
	}
	for i, e := range employers {
		owner := users[i].ID
		cid := seedCompany(owner, e)
		for j := 0; j < 6; j++ {
			index := i*6 + j
			job := positions[(i*5+j)%len(positions)]
			vid := seedVacancy(owner, cid, e, job, index)
			for k := 0; k < 2; k++ {
				u := people[(index*3+k)%len(people)]
				stage := (index + k + 2) % 3
				app := seedApplication(owner, vid, u, stage)
				if j == 0 && k == 0 {
					seedChat(owner, u, job.title)
					if i == 0 {
						seedLive(owner, cid, u, app)
					}
				}
			}
		}
		fmt.Println(e.name, "ready")
	}
}
func seedLive(owner, cid string, u demoUser, app string) {
	result := rpc(assessmentTemplates, "CreateTemplate", object{"company_id": cid, "title": "Пары посылок", "create_request_id": demoKey(cid + "/task-v2")}, owner)
	tid := field(result, "template")["id"]
	rid := text(field(result, "revision"), "id")
	req := object{"template_id": tid, "revision_id": rid}
	get := func() object { return field(rpc(assessmentTemplates, "GetRevision", req, owner), "revision") }
	rev := get()
	if rev["status"] != "REVISION_STATUS_PUBLISHED" {
		if len(scenarioArray(rev, "tasks")) == 0 {
			var buf bytes.Buffer
			zipfile := zip.NewWriter(&buf)
			f, err := zipfile.Create("cases.json")
			must(err)
			_, err = f.Write([]byte(`[{"input":"1 2\n","output":"3"},{"input":"0 0\n","output":"0"},{"input":"125 63\n","output":"188"}]`))
			must(err)
			must(zipfile.Close())
			upload := scenarioUploadResource("assessment", "assessment_test_suite", "assessment_revision", rid, owner, "cases.zip", buf.Bytes())
			if nested(upload, "file.state") != "FILE_STATE_READY" {
				panic("suite scan failed")
			}
			config := object{"assessment_type": "ASSESSMENT_TYPE_LIVE_CODING", "time_limit_minutes": 60, "passing_threshold_basis_points": 6000, "scoring_policy": object{"algorithm_version": "v1", "live_coding_rubric": object{"criteria": []object{{"key": "quality", "title": "Корректность решения", "weight_basis_points": 10000}}}}}
			task := object{"id": demoKey(rid), "title": "Общий вес двух отправлений", "instructions": "На вход подаются два целых числа от 0 до 1000000, разделённые пробелом. Выведите их сумму. Пример входа 1 2, ответ 3.", "max_score_hundredths": "100", "allowed_languages": []string{"go", "python", "javascript"}, "test_suite_file_id": nested(upload, "file.id")}
			rpc(assessmentTemplates, "UpdateRevision", object{"template_id": tid, "revision_id": rid, "expected_version": rev["version"], "configuration": config, "tasks": []object{task}}, owner)
			rev = get()
		}
		rpc(assessmentTemplates, "PublishRevision", object{"template_id": tid, "revision_id": rid, "expected_version": rev["version"]}, owner)
	}
	list := rpc(assessmentSessions, "GetMyAssignedAssessments", object{"page_size": 50}, u.ID)
	var sid string
	var previous int
	for _, row := range scenarioArray(list, "assessments") {
		s := field(scenarioObject(row), "session")
		if s["application_id"] == app && s["revision_id"] == rid {
			previous++
			if s["status"] == "SESSION_STATUS_SCHEDULED" || s["status"] == "SESSION_STATUS_IN_PROGRESS" {
				sid = text(s, "id")
				break
			}
		}
	}
	if sid == "" {
		result = rpc(assessmentSessions, "AssignAssessment", object{"create_request_id": demoKey(fmt.Sprintf("%s/live-v2/%d", app, previous)), "revision_id": rid, "candidate_id": u.Candidate, "application_id": app, "valid_until": time.Now().UTC().Add(14 * 24 * time.Hour).Format(time.RFC3339), "reviewer_identity_ids": []string{owner}}, owner)
		sid = text(field(result, "session"), "id")
	}
	allow(owner, "assessment_session", sid, "view_session", "join_live_coding", "review_session", "view_report")
	allow(u.ID, "assessment_session", sid, "join_live_coding")
	fmt.Println("Live coding: http://127.0.0.1:13000/live/" + sid)
}
