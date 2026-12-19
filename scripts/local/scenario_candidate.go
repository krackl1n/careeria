package main

import (
	"github.com/google/uuid"
	"time"
)

func scenarioCandidate() {
	actor := scenarioIdentityFixture()
	service := "careeria.candidate.v1.CandidateProfileService"
	query := "careeria.candidate.v1.CandidateQueryService"
	resumes := "careeria.candidate.v1.ResumeService"
	var p object
	var id string
	current := func() object { return field(scenarioRPC(query, "GetMyProfile", object{}, actor), "profile") }
	profileVersion := func() any { return field(current(), "profile")["version"] }
	scenarioCheck("candidate", "P01", "Новый профиль: ACTIVE/PRIVATE/HIDDEN/NOT_LOOKING; идемпотентное создание", func() {
		in := object{"create_request_id": uuid.NewString(), "details": object{"display_name": "Scenario candidate", "timezone": "Europe/Moscow"}}
		p = field(scenarioRPC(service, "CreateProfile", in, actor), "profile")
		id = text(p, "candidate_id")
		grant("candidate", id)
		scenarioAssert(p["lifecycle"] == "PROFILE_LIFECYCLE_ACTIVE" && p["visibility"] == "PROFILE_VISIBILITY_PRIVATE" && p["contact_visibility"] == "CONTACT_VISIBILITY_HIDDEN" && p["search_status"] == "JOB_SEARCH_STATUS_NOT_LOOKING", "небезопасные defaults профиля")
		replay := scenarioRPC(service, "CreateProfile", in, actor)
		scenarioAssert(field(replay, "profile")["candidate_id"] == id, "дубликат профиля")
		scenarioData["candidate"] = object{"actor": actor, "id": id}
	})
	scenarioCheck("candidate", "P02", "Собственный профиль читается, постороннему собственный профиль не создаётся", func() {
		scenarioAssert(field(current(), "profile")["candidate_id"] == id, "не тот профиль")
		scenarioRPC(query, "GetMyProfile", object{}, scenarioIdentityFixture(), 404)
	})
	scenarioCheck("candidate", "P03", "Частичное обновление и явная очистка headline", func() {
		for _, headline := range []string{"Backend engineer", ""} {
			p = field(scenarioRPC(service, "UpdateProfile", object{"candidate_id": id, "expected_version": profileVersion(), "update_mask": "headline", "details": object{"headline": headline}}, actor), "profile")
		}
		details := field(p, "details")
		scenarioAssert(details["display_name"] == "Scenario candidate", "маска затёрла display_name")
		scenarioAssert(details["headline"] == nil || details["headline"] == "", "очистка не сработала")
	})
	for _, child := range []struct {
		id      string
		add     string
		update  string
		remove  string
		field   string
		key     string
		details object
	}{
		{id: "P04", add: "AddExperience", update: "UpdateExperience", remove: "RemoveExperience", field: "experience", key: "experience_id", details: object{"company_name": "Scenario LLC", "title": "Developer", "started_on": object{"year": 2020, "month": 1, "day": 1}}},
		{id: "P05", add: "AddEducation", update: "UpdateEducation", remove: "RemoveEducation", field: "education", key: "education_id", details: object{"institution": "Scenario University", "program": "Computer Science", "started_on": object{"year": 2016, "month": 9, "day": 1}}},
	} {
		scenarioCheck("candidate", child.id, "Добавление, изменение и удаление независимой записи; ошибочный период не сохраняется", func() {
			r := scenarioRPC(service, child.add, object{"candidate_id": id, "expected_profile_version": profileVersion(), "create_request_id": uuid.NewString(), "details": child.details}, actor)
			entity := field(r, child.field)
			updated := clone(child.details)
			updated["ended_on"] = object{"year": 2023, "month": 6, "day": 1}
			r = scenarioRPC(service, child.update, object{"candidate_id": id, "expected_profile_version": profileVersion(), child.key: entity[child.key], "expected_version": entity["version"], "details": updated}, actor)
			entity = field(r, child.field)
			invalid := clone(updated)
			invalid["ended_on"] = object{"year": 2010, "month": 1, "day": 1}
			scenarioRPC(service, child.update, object{"candidate_id": id, "expected_profile_version": profileVersion(), child.key: entity[child.key], "expected_version": entity["version"], "details": invalid}, actor, 400)
			scenarioRPC(service, child.remove, object{"candidate_id": id, "expected_profile_version": profileVersion(), child.key: entity[child.key], "expected_version": entity["version"]}, actor)
		})
	}
	scenarioCheck("candidate", "P06", "Набор навыков заменяется атомарно со своей версией", func() {
		own := current()
		skills := field(own, "skills")
		r := scenarioRPC(service, "SetSkills", object{"candidate_id": id, "expected_profile_version": field(own, "profile")["version"], "expected_version": skills["version"], "skills": []object{{"skill_key": "go", "display_name": "Go", "self_assessed_level": "SKILL_LEVEL_ADVANCED"}}}, actor)
		scenarioAssert(len(scenarioArray(field(r, "skills"), "skills")) == 1, "навык не записан")
	})
	scenarioCheck("candidate", "P07", "Предпочтения с корректным диапазоном компенсации и валютой", func() {
		own := current()
		preferences := field(own, "preferences")
		scenarioRPC(service, "UpdatePreferences", object{"candidate_id": id, "expected_profile_version": field(own, "profile")["version"], "expected_version": preferences["version"], "details": object{"desired_roles": []string{"Backend Developer"}, "work_formats": []string{"WORK_FORMAT_REMOTE"}, "compensation": object{"minimum": "1000", "maximum": "2000", "currency": "USD", "period": "COMPENSATION_PERIOD_MONTH"}}}, actor)
	})
	scenarioCheck("candidate", "P08", "Изменение поиска не открывает приватный профиль", func() {
		p = field(scenarioRPC(service, "ChangeJobSearchStatus", object{"candidate_id": id, "expected_version": profileVersion(), "search_status": "JOB_SEARCH_STATUS_OPEN_TO_WORK"}, actor), "profile")
		scenarioAssert(p["visibility"] == "PROFILE_VISIBILITY_PRIVATE", "статус открыл профиль")
	})
	scenarioCheck("candidate", "P09", "Явная публикация профиля без раскрытия контактов", func() {
		p = field(scenarioRPC(service, "ChangeVisibility", object{"candidate_id": id, "expected_version": profileVersion(), "visibility": "PROFILE_VISIBILITY_RECRUITERS", "contact_visibility": "CONTACT_VISIBILITY_HIDDEN"}, actor), "profile")
	})
	scenarioCheck("candidate", "V01", "Поиск рекрутером с явно выданным разрешением; ограниченная страница без контактов", func() {
		r := scenarioRPC(query, "ListDiscoverableCandidates", object{"page_size": 1}, fixture["owner"])
		scenarioAssert(len(scenarioArray(r, "candidates")) <= 1, "нарушен размер страницы")
	})
	scenarioCheck("candidate", "V02", "Разрешённое чтение рекрутером и сокрытие для постороннего", func() {
		scenarioRPC(query, "GetCandidateProfile", object{"candidate_id": id}, fixture["owner"])
		scenarioRPC(query, "GetCandidateProfile", object{"candidate_id": id}, fixture["outsider"], 404)
	})
	scenarioNote("candidate", "V03", "NOT_IMPLEMENTED", "Нет RPC выдачи контактов Candidate; цель в документации явно проектируемая, формат/договор с Identity не определён")
	scenarioNote("candidate", "I01", "NOT_IMPLEMENTED", "Нет RPC PrepareApplicationData; Hiring принимает только vacancy_id/candidate_id, снимок и независимая File binding отклика отсутствуют")
	var resume object
	var version object
	var second object
	content := []byte("%PDF-1.4\nScenario resume audit\n%%EOF\n")
	scenarioCheck("candidate", "R01", "Начало резюме через настоящий File/SeaweedFS", func() {
		r := scenarioRPC(resumes, "BeginResumeUpload", object{"candidate_id": id, "expected_profile_version": profileVersion(), "operation_id": uuid.NewString(), "title": "Scenario resume", "language": "en", "original_filename": "scenario.pdf"}, actor)
		resume = field(r, "resume")
		version = field(r, "resume_version")
		upload(field(r, "upload"), content)
	})
	complete := func(v object) (object, object) {
		for n := 0; n < 40; n++ {
			r := scenarioRPC(resumes, "CompleteResumeUpload", object{"candidate_id": id, "expected_profile_version": profileVersion(), "resume_version_id": v["resume_version_id"], "expected_version": v["version"]}, actor)
			v = field(r, "resume_version")
			res := field(r, "resume")
			if v["status"] == "RESUME_VERSION_STATUS_READY" {
				return res, v
			}
			time.Sleep(time.Second)
		}
		panic("Resume did not reach READY")
	}
	scenarioCheck("candidate", "R03", "Complete -> CHECKING -> READY после MIME/размера/SHA/ClamAV", func() { resume, version = complete(version) })
	scenarioCheck("candidate", "R02", "Новая версия не меняет текущую до явной активации", func() {
		r := scenarioRPC(resumes, "BeginResumeVersionUpload", object{"candidate_id": id, "expected_profile_version": profileVersion(), "resume_id": resume["resume_id"], "expected_version": resume["version"], "operation_id": uuid.NewString(), "original_filename": "scenario-v2.pdf"}, actor)
		resume = field(r, "resume")
		second = field(r, "resume_version")
		upload(field(r, "upload"), content)
		resume, second = complete(second)
		scenarioAssert(resume["active_version_id"] == version["resume_version_id"], "новая версия активировалась сама")
	})
	scenarioCheck("candidate", "R04", "Метаданные резюме, список и история версий без массовой выдачи URL", func() {
		scenarioRPC(query, "GetResume", object{"resume_id": resume["resume_id"]}, actor)
		scenarioRPC(query, "ListResumes", object{"candidate_id": id, "page_size": 20}, actor)
		r := scenarioRPC(query, "ListResumeVersions", object{"resume_id": resume["resume_id"], "page_size": 20}, actor)
		scenarioAssert(len(scenarioArray(r, "resume_versions")) == 2, "неполная история версий")
	})
	scenarioCheck("candidate", "R05", "Переименование без замены файла", func() {
		resume = field(scenarioRPC(resumes, "RenameResume", object{"candidate_id": id, "expected_profile_version": profileVersion(), "resume_id": resume["resume_id"], "expected_version": resume["version"], "title": "Renamed audit resume"}, actor), "resume")
	})
	scenarioCheck("candidate", "R06", "Явная активация второй READY-версии", func() {
		resume = field(scenarioRPC(resumes, "ActivateResumeVersion", object{"candidate_id": id, "expected_profile_version": profileVersion(), "resume_id": resume["resume_id"], "expected_version": resume["version"], "resume_version_id": second["resume_version_id"], "expected_resume_version": second["version"]}, actor), "resume")
		scenarioAssert(resume["active_version_id"] == second["resume_version_id"], "не выбрана новая версия")
	})
	scenarioCheck("candidate", "R07", "Выбор основного резюме через версию предпочтения", func() {
		own := current()
		scenarioRPC(resumes, "SetPrimaryResume", object{"candidate_id": id, "expected_profile_version": field(own, "profile")["version"], "resume_id": resume["resume_id"], "expected_version": field(own, "resume_preference")["version"], "expected_resume_version": resume["version"], "expected_document_version": second["version"]}, actor)
	})
	scenarioCheck("candidate", "R08", "Скачивание байтов выбранного READY-документа", func() {
		r := scenarioRPC(resumes, "GetResumeDownloadURL", object{"resume_version_id": second["resume_version_id"]}, actor)
		download(text(r, "url"), content)
	})
	scenarioCheck("candidate", "R09", "Отмена незавершённой новой версии", func() {
		r := scenarioRPC(resumes, "BeginResumeVersionUpload", object{"candidate_id": id, "expected_profile_version": profileVersion(), "resume_id": resume["resume_id"], "expected_version": resume["version"], "operation_id": uuid.NewString(), "original_filename": "cancelled.pdf"}, actor)
		v := field(r, "resume_version")
		scenarioRPC(resumes, "CancelResumeUpload", object{"candidate_id": id, "resume_version_id": v["resume_version_id"], "expected_version": v["version"]}, actor)
		resume = field(scenarioRPC(query, "GetResume", object{"resume_id": resume["resume_id"]}, actor), "resume")
	})
	scenarioCheck("candidate", "P10", "Архив закрывает запись, скрывает профиль и контакты", func() {
		p = field(scenarioRPC(service, "ArchiveProfile", object{"candidate_id": id, "expected_version": profileVersion()}, actor), "profile")
		scenarioAssert(p["visibility"] == "PROFILE_VISIBILITY_PRIVATE" && p["contact_visibility"] == "CONTACT_VISIBILITY_HIDDEN", "архив не скрыл профиль")
		scenarioRPC(query, "GetCandidateProfile", object{"candidate_id": id}, fixture["owner"], 404)
		scenarioRPC(service, "UpdateProfile", object{"candidate_id": id, "expected_version": p["version"], "update_mask": "headline", "details": object{"headline": "Forbidden"}}, actor, 400)
	})
	scenarioCheck("candidate", "P11", "Восстановление с PRIVATE/HIDDEN/NOT_LOOKING", func() {
		p = field(scenarioRPC(service, "RestoreProfile", object{"candidate_id": id, "expected_version": profileVersion()}, actor), "profile")
		scenarioAssert(p["search_status"] == "JOB_SEARCH_STATUS_NOT_LOOKING" && p["visibility"] == "PROFILE_VISIBILITY_PRIVATE", "восстановление вернуло публикацию")
	})
	scenarioCheck("candidate", "R10", "Удаление резюме снимает primary и запрещает новое скачивание", func() {
		own := current()
		scenarioRPC(resumes, "DeleteResume", object{"candidate_id": id, "expected_profile_version": field(own, "profile")["version"], "resume_id": resume["resume_id"], "expected_version": resume["version"], "expected_preference_version": field(own, "resume_preference")["version"]}, actor)
		scenarioRPC(resumes, "GetResumeDownloadURL", object{"resume_version_id": second["resume_version_id"]}, actor, 404)
	})
	scenarioCheck("candidate", "R11", "Worker освобождает File binding после Delete без пользовательского RPC", func() {
		fileActor := scenarioFileActor("candidate")
		ready := false
		for n := 0; n < 20; n++ {
			r := scenarioRPC("careeria.file.v1.FileUploadService", "GetUploadOperation", object{"operation_id": version["operation_id"]}, fileActor)
			if nested(r, "upload.binding.status") == "FILE_BINDING_STATUS_RELEASED" {
				ready = true
				break
			}
			time.Sleep(time.Second)
		}
		scenarioAssert(ready, "binding не освобождён")
	})
}
