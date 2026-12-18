package main

import (
	"github.com/google/uuid"
	"strings"
	"time"
)

func scenarioHiring() {
	owner := fixture["owner"]
	apps := "careeria.hiring.v1.ApplicationService"
	interviews := "careeria.hiring.v1.InterviewService"
	offers := "careeria.hiring.v1.OfferService"
	candidate := text(domainState, "candidate")
	newApplication := func() string {
		c := text(field(domainState, "company"), "id")
		v := scenarioRPC("careeria.vacancy.v1.VacancyService", "CreateDraftVacancy", object{"create_request_id": uuid.NewString(), "company_id": c, "details": object{"title": "Hiring scenario vacancy", "description": strings.Repeat("Backend systems position. ", 4), "work_format": "WORK_FORMAT_REMOTE", "skills": []object{{"skill_key": "go", "display_name": "Go"}}}}, owner)
		vid := text(v, "vacancy_id")
		grant("vacancy", vid)
		scenarioRPC("careeria.vacancy.v1.VacancyService", "PublishVacancy", object{"vacancy_id": vid, "expected_version": v["version"]}, owner)
		a := scenarioRPC(apps, "ApplyVacancy", object{"vacancy_id": vid, "candidate_id": candidate}, owner)
		id := text(a, "application_id")
		grant("application", id)
		return id
	}
	getApp := func(id string) object {
		return field(scenarioRPC(apps, "GetApplication", object{"application_id": id}, owner), "application")
	}
	change := func(id, stage string) {
		scenarioRPC(apps, "ChangeStage", object{"application_id": id, "expected_version": getApp(id)["version"], "stage": stage, "reason": "Scenario stage"}, owner)
	}
	var application string
	scenarioCheck("hiring", "A01", "Отклик на опубликованную вакансию; отрицательный тест закрытой/несуществующей вакансии при явно выданном праве", func() {
		application = newApplication()
		scenarioData["hiring_application"] = application
		missing := uuid.NewString()
		grant("vacancy", missing)
		scenarioRPC(apps, "ApplyVacancy", object{"vacancy_id": missing, "candidate_id": candidate}, owner, 400, 404)
		closed := text(field(scenarioData, "vacancy"), "id")
		scenarioRPC(apps, "ApplyVacancy", object{"vacancy_id": closed, "candidate_id": candidate}, owner, 400, 404)

	})
	scenarioCheck("hiring", "A02", "Переходы этапов, отказ и отзыв отдельных откликов", func() {
		change(application, "PIPELINE_STAGE_SCREENING")
		change(application, "PIPELINE_STAGE_INTERVIEW")
		rejected := newApplication()
		scenarioRPC(apps, "RejectApplication", object{"application_id": rejected, "expected_version": getApp(rejected)["version"], "code": "REJECT_CODE_NOT_QUALIFIED", "comment": "Scenario rejection"}, owner)
		withdrawn := newApplication()
		scenarioRPC(apps, "WithdrawApplication", object{"application_id": withdrawn, "expected_version": getApp(withdrawn)["version"], "reason": "Scenario withdrawal"}, owner)
	})
	scenarioCheck("hiring", "A03", "Текущий этап и последовательная история", func() {
		a := getApp(application)
		scenarioAssert(a["current_stage"] == "PIPELINE_STAGE_INTERVIEW", "этап не INTERVIEW")
		r := scenarioRPC(apps, "GetPipelineHistory", object{"application_id": application}, owner)
		scenarioAssert(len(scenarioArray(r, "transitions")) >= 3, "неполная история этапов")
	})
	scenarioNote("hiring", "A04", "DEFERRED", "В Hiring нет потребителя событий Assessment. Реализация Integration отложена")
	schedule := func(id, format string) object {
		return scenarioRPC(interviews, "ScheduleInterview", object{"application_id": id, "interview_type": "INTERVIEW_TYPE_TECHNICAL", "format": format, "scheduled_start_at": auditFuture(1), "scheduled_end_at": auditFuture(2), "location": "Scenario office", "participants": []object{{"identity_id": owner, "role": "PARTICIPANT_ROLE_LEAD_INTERVIEWER"}, {"identity_id": fixture["peer"], "role": "PARTICIPANT_ROLE_CANDIDATE"}}}, owner)
	}
	getInterview := func(id string) object {
		return field(scenarioRPC(interviews, "GetInterview", object{"interview_id": id}, owner), "interview")
	}
	var interview string
	scenarioCheck("hiring", "I01", "Назначение очного интервью и проверка его участников", func() {
		r := schedule(application, "MEETING_FORMAT_ONSITE")
		interview = text(r, "interview_id")
		grant("interview", interview)
		scenarioData["interview"] = interview
	})
	scenarioCheck("hiring", "I02", "Оценка интервьюером и отказ для неверной оценки", func() {
		scenarioRPC(interviews, "SubmitFeedback", object{"interview_id": interview, "expected_version": getInterview(interview)["version"], "score": 5, "notes": "Scenario feedback"}, owner)
		scenarioRPC(interviews, "SubmitFeedback", object{"interview_id": interview, "expected_version": getInterview(interview)["version"], "score": 6}, owner, 400)
	})
	scenarioCheck("hiring", "I03", "Чтение интервью и очных инструкций доступа", func() {
		i := getInterview(interview)
		scenarioAssert(len(scenarioArray(i, "feedback")) == 1, "feedback не сохранён")
		scenarioRPC(interviews, "GetMeetingAccess", object{"interview_id": interview}, owner)
		scenarioRPC(interviews, "ListInterviewsByApplication", object{"application_id": application}, owner)
	})
	scenarioCheck("hiring", "I04", "Завершение и отмена разных интервью", func() {
		scenarioRPC(interviews, "CompleteInterview", object{"interview_id": interview, "expected_version": getInterview(interview)["version"]}, owner)
		second := text(schedule(application, "MEETING_FORMAT_ONSITE"), "interview_id")
		grant("interview", second)
		scenarioRPC(interviews, "CancelInterview", object{"interview_id": second, "expected_version": getInterview(second)["version"], "reason": "Scenario cancellation"}, owner)
	})
	scenarioCheck("hiring", "C01", "Реальный LiveKit: комната, подписанный токен участника, запрет постороннему, Cancel и удаление комнаты", func() {
		online := text(schedule(application, "MEETING_FORMAT_ONLINE_LIVEKIT"), "interview_id")
		grant("interview", online)
		room := "interview-" + online
		scenarioAssert(scenarioLiveKitRoomExists(room), "LiveKit room was not created")
		access := scenarioRPC(interviews, "GetMeetingAccess", object{"interview_id": online}, owner)
		scenarioAssert(text(access, "join_url") == env["LIVEKIT_PUBLIC_URL"], "unexpected LiveKit public URL")
		scenarioLiveKitToken(text(access, "token"), room, owner)
		scenarioRPC(interviews, "GetMeetingAccess", object{"interview_id": online}, fixture["outsider"], 403, 404)
		scenarioRPC(interviews, "CancelInterview", object{"interview_id": online, "expected_version": getInterview(online)["version"], "reason": "Scenario online cancellation"}, owner)
		scenarioAssert(!scenarioLiveKitRoomExists(room), "LiveKit room was not deleted")
		scenarioRPC(interviews, "GetMeetingAccess", object{"interview_id": online}, owner, 400)
	})

	var offer string
	createOffer := func(id string) string {
		return text(scenarioRPC(offers, "CreateOffer", object{"application_id": id, "expected_application_version": getApp(id)["version"], "compensation": "100000", "currency": "USD", "grade": "Senior", "expires_at": auditFuture(48)}, owner), "offer_id")
	}
	getOffer := func(id string) object {
		return field(scenarioRPC(offers, "GetOffer", object{"offer_id": id}, owner), "offer")
	}
	scenarioCheck("hiring", "O01", "Создание оффера после завершённого интервью с feedback", func() {
		offer = createOffer(application)
		scenarioAssert(getOffer(offer)["status"] == "OFFER_STATUS_DRAFT", "оффер не DRAFT")
		scenarioData["offer"] = offer
	})
	scenarioCheck("hiring", "O02", "Отправка оффера сохраняет связанный этап приложения", func() {
		scenarioRPC(offers, "SendOffer", object{"offer_id": offer, "expected_version": getOffer(offer)["version"]}, owner)
		scenarioAssert(getApp(application)["current_stage"] == "PIPELINE_STAGE_OFFER_PENDING", "не OFFER_PENDING")
	})
	prepare := func() string {
		id := newApplication()
		change(id, "PIPELINE_STAGE_SCREENING")
		change(id, "PIPELINE_STAGE_INTERVIEW")
		i := text(schedule(id, "MEETING_FORMAT_ONSITE"), "interview_id")
		grant("interview", i)
		scenarioRPC(interviews, "SubmitFeedback", object{"interview_id": i, "expected_version": getInterview(i)["version"], "score": 4, "notes": "Audit"}, owner)
		scenarioRPC(interviews, "CompleteInterview", object{"interview_id": i, "expected_version": getInterview(i)["version"]}, owner)
		return id
	}
	scenarioCheck("hiring", "O03", "Принятие и отклонение офферов на отдельных откликах", func() {
		scenarioRPC(offers, "AcceptOffer", object{"offer_id": offer, "expected_version": getOffer(offer)["version"], "expected_application_version": getApp(application)["version"]}, owner)
		scenarioAssert(getApp(application)["current_stage"] == "PIPELINE_STAGE_OFFER_ACCEPTED", "принятие не изменило отклик")
		id := prepare()
		o := createOffer(id)
		scenarioRPC(offers, "SendOffer", object{"offer_id": o, "expected_version": getOffer(o)["version"]}, owner)
		scenarioRPC(offers, "DeclineOffer", object{"offer_id": o, "expected_version": getOffer(o)["version"], "expected_application_version": getApp(id)["version"], "reason": "Scenario decline"}, owner)
	})
	scenarioCheck("hiring", "O04", "Отзыв отдельного оффера с CAS", func() {
		id := prepare()
		o := createOffer(id)
		scenarioRPC(offers, "RevokeOffer", object{"offer_id": o, "expected_version": getOffer(o)["version"], "expected_application_version": getApp(id)["version"], "reason": "Scenario revoke"}, owner)
		scenarioAssert(getOffer(o)["status"] == "OFFER_STATUS_REVOKED", "оффер не REVOKED")
	})
	scenarioCheck("hiring", "O05", "Таймер и событие истечения оффера после сдвига дат тестовой записи", func() {
		id := prepare()
		offerID := createOffer(id)
		scenarioRPC(offers, "SendOffer", object{"offer_id": offerID, "expected_version": getOffer(offerID)["version"]}, owner)
		// Move only this fixture past the 24-hour minimum offer lifetime.
		scenarioSQL("hiring", "UPDATE public.job_offers SET created_at=created_at-interval '49 hours',updated_at=updated_at-interval '49 hours',expires_at=expires_at-interval '49 hours' WHERE id='"+uuid.MustParse(offerID).String()+"'")
		for attempt := 0; attempt < 18; attempt++ {
			time.Sleep(time.Second)
			if getOffer(offerID)["status"] == "OFFER_STATUS_EXPIRED" {
				scenarioAssert(scenarioSQL("hiring", "SELECT count(*) FROM public.outbox_messages WHERE aggregate_id='"+uuid.MustParse(offerID).String()+"' AND event_type='hiring.offer.expired'") == "1", "Expected one OfferExpired event")
				return
			}
		}
		panic("Hiring offer did not expire")
	})
}
