package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

func scenarioInvitationDelivery() string {
	owner, peer := fixture["owner"], fixture["peer"]
	company := field(scenarioRPC("careeria.company.v1.CompanyService", "CreateCompany", object{
		"create_request_id": uuid.NewString(), "details": object{"name": "Notification delivery check"},
	}, owner), "company")
	grant("company", text(company, "id"))
	invite := object{
		"company_id": company["id"], "expected_company_version": company["version"],
		"create_request_id": uuid.NewString(), "invitee_identity_id": peer,
		"proposed_role": "MEMBER_ROLE_RECRUITER", "expires_at": auditFuture(24),
	}
	membership := "careeria.company.v1.MembershipService"
	result := scenarioRPC(membership, "InviteMember", invite, owner)
	id := text(field(result, "invitation"), "id")
	replay := scenarioRPC(membership, "InviteMember", invite, owner)
	scenarioAssert(nested(replay, "invitation.id") == id, "повтор создал новое приглашение")
	for n := 0; n < 25; n++ {
		page := scenarioRPC("careeria.notification.v1.NotificationService", "GetInbox", object{"page_size": 50}, peer)
		matches := 0
		for _, item := range scenarioArray(page, "notifications") {
			if strings.Contains(text(scenarioObject(item), "body"), id) {
				matches++
			}
		}
		if matches > 0 {
			scenarioAssert(matches == 1, "дубли приглашения в IN_APP")
			eventID := scenarioSQL("company", fmt.Sprintf("SELECT event_id FROM public.outbox_messages WHERE aggregate_id='%s' AND event_type='InvitationCreated' AND status='PUBLISHED'", id))
			if _, err := uuid.Parse(eventID); err == nil {
				scenarioAssert(scenarioSQL("notification", fmt.Sprintf("SELECT outcome FROM public.processed_events WHERE source_event_id='%s' AND consumer='notification'", eventID)) == "SCHEDULED", "нет записи о принятом событии Kafka")
				scenarioAssert(scenarioSQL("notification", fmt.Sprintf("SELECT count(*) FROM public.delivery_jobs WHERE template_payload->>'invitation_id'='%s' AND recipient_id='%s'", id, peer)) == "2", "должно быть ровно две задачи, по одной на канал")
				return id
			}
		}
		time.Sleep(600 * time.Millisecond)
	}
	panic("не подтверждена доставка приглашения через Kafka в IN_APP")
}

func scenarioMailpit(path string) object {
	endpoint := "http://127.0.0.1:" + setting("MAILPIT_HTTP_PUBLISHED_PORT", "8025") + "/api/v1/" + path
	res, err := (&http.Client{Timeout: 4 * time.Second}).Get(endpoint)
	must(err)
	defer res.Body.Close()
	scenarioAssert(res.StatusCode == 200, "Mailpit HTTP "+res.Status)
	var body object
	must(json.NewDecoder(res.Body).Decode(&body))
	return body
}

func scenarioInvitationEmail(id string) {
	scenarioAssert(id != "", "нет приглашения для проверки email")
	for i := 0; i < 22; i++ {
		result := scenarioSQL("notification", fmt.Sprintf(`
 SELECT a.provider_message_id
 FROM public.delivery_jobs j
 JOIN public.template_revisions r ON r.id=j.template_revision_id
 JOIN public.delivery_attempts a ON a.job_id=j.id
 WHERE j.template_payload->>'invitation_id'='%s'
   AND j.status='SUCCEEDED' AND a.status='SUCCEEDED' AND r.channel='EMAIL'`, id))
		if result != "" {
			messages := scenarioArray(scenarioMailpit("messages?limit=100"), "messages")
			matches := 0
			for _, item := range messages {
				summary := scenarioObject(item)
				if strings.Trim(text(summary, "MessageID"), "<>") != result {
					continue
				}
				matches++
				mail := scenarioMailpit("message/" + url.PathEscape(text(summary, "ID")))
				to := scenarioArray(mail, "To")
				scenarioAssert(len(to) == 1 && scenarioObject(to[0])["Address"] == "peer-"+fixture["peer"]+"@example.invalid", "письмо отправлено другому адресату")
				scenarioAssert(strings.Contains(text(mail, "Text"), id), "в письме нет номера приглашения")
			}
			scenarioAssert(matches == 1, "в Mailpit ожидалось ровно одно письмо")
			return
		}
		time.Sleep(time.Second)
	}
	panic("SMTP-доставка приглашения не завершилась")
}
