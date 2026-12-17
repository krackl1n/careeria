package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func scenarioNotification() {
	service := "careeria.notification.v1.NotificationService"
	owner, peer := fixture["owner"], fixture["peer"]
	input := func(at string) object {
		return object{"create_request_id": uuid.NewString(), "recipient_id": peer, "template_revision_id": fixture["revision"], "scheduled_at": at}
	}
	var job object
	scenarioCheck("notification", "N01", "Планирование IN_APP и идемпотентность ключа", func() {
		in := input(auditFuture(2))
		job = field(scenarioRPC(service, "ScheduleNotification", in, owner), "job")
		again := scenarioRPC(service, "ScheduleNotification", in, owner)
		scenarioAssert(nested(again, "job.id") == job["id"], "дубликат job")
	})
	scenarioCheck("notification", "N02", "Отмена PENDING до захвата worker", func() {
		scenarioRPC(service, "CancelNotification", object{"job_id": job["id"], "expected_version": job["version"]}, owner)
		scenarioAssert(scenarioSQL("notification", fmt.Sprintf("SELECT status FROM public.delivery_jobs WHERE id='%s'", job["id"])) == "CANCELLED", "задача не CANCELLED")
	})
	var invitation string
	scenarioCheck("notification", "N03", "Повтор InviteMember даёт одно событие Company в Kafka, одну запись IN_APP и две задачи доставки", func() {
		invitation = scenarioInvitationDelivery()
	})
	var delivery object
	scenarioCheck("notification", "N04", "Рабочий pool захватывает готовую job с устойчивым lease", func() {
		delivery = field(scenarioRPC(service, "ScheduleNotification", input(time.Now().UTC().Format(time.RFC3339)), owner), "job")
		for n := 0; n < 20; n++ {
			state := scenarioSQL("notification", fmt.Sprintf("SELECT attempt_count FROM public.delivery_jobs WHERE id='%s'", delivery["id"]))
			if state != "0" {
				return
			}
			time.Sleep(time.Second)
		}
		panic("worker не захватил job")
	})
	scenarioCheck("notification", "N05", "Execute рендерит и сохраняет IN_APP в inbox", func() {
		for n := 0; n < 20; n++ {
			state := scenarioSQL("notification", fmt.Sprintf("SELECT status FROM public.delivery_jobs WHERE id='%s'", delivery["id"]))
			if state == "SUCCEEDED" {
				scenarioAssert(scenarioSQL("notification", fmt.Sprintf("SELECT count(*) FROM public.in_app_notifications WHERE delivery_job_id='%s'", delivery["id"])) == "1", "не создано одно inbox item")
				return
			}
			time.Sleep(time.Second)
		}
		panic("доставка не завершилась")
	})
	scenarioCheck("notification", "N05", "Проверенный адрес из Identity по gRPC и ровно одно письмо с номером приглашения в локальном Mailpit", func() {
		scenarioInvitationEmail(invitation)
	})
	scenarioCheck("notification", "N06", "Восстановление истёкшего lease после имитации падения worker (только SQL fixture)", func() {
		recovering := field(scenarioRPC(service, "ScheduleNotification", input(auditFuture(2)), owner), "job")
		id := text(recovering, "id")
		scenarioSQL("notification", fmt.Sprintf("UPDATE public.delivery_jobs SET status='PROCESSING',attempt_count=1,lease_token='%s',lease_until=now()-interval '1 second',scheduled_at=now(),version=version+1,updated_at=now() WHERE id='%s'", uuid.NewString(), id))
		for n := 0; n < 30; n++ {
			observed := scenarioSQL("notification", fmt.Sprintf("SELECT status||':'||attempt_count FROM public.delivery_jobs WHERE id='%s'", id))
			if observed == "SUCCEEDED:2" {
				return
			}
			time.Sleep(time.Second)
		}
		panic("истёкший lease не восстановлен с новой попыткой")
	})
	scenarioCheck("notification", "N07", "Inbox получателя, пагинация и изоляция от постороннего", func() {
		first := scenarioRPC(service, "GetInbox", object{"page_size": 1}, peer)
		firstItems := scenarioArray(first, "notifications")
		scenarioAssert(len(firstItems) == 1, "неверный размер первой страницы")
		continuation := object{"page_size": 1, "page_token": text(first, "next_page_token")}
		second := scenarioRPC(service, "GetInbox", continuation, peer)
		secondItems := scenarioArray(second, "notifications")
		scenarioAssert(len(secondItems) == 1 && scenarioObject(firstItems[0])["id"] != scenarioObject(secondItems[0])["id"], "повтор страницы уведомлений")
		outsider := fixture["outsider"]
		scenarioRPC(service, "GetInbox", continuation, outsider, 400)
		for _, actor := range []string{peer, outsider} {
			page := scenarioRPC(service, "GetInbox", object{"page_size": 100}, actor)
			var ids []string
			found := false
			for _, value := range scenarioArray(page, "notifications") {
				item := scenarioObject(value)
				ids = append(ids, uuid.MustParse(text(item, "id")).String())
				if item["delivery_job_id"] == delivery["id"] {
					found = true
				}
			}
			scenarioAssert(found == (actor == peer), "контрольное уведомление видно не тому получателю")
			if len(ids) > 0 {
				query := fmt.Sprintf("SELECT count(*) FROM public.in_app_notifications WHERE recipient_id='%s' AND id=ANY('{%s}'::uuid[])", uuid.MustParse(actor), strings.Join(ids, ","))
				scenarioAssert(scenarioSQL("notification", query) == fmt.Sprint(len(ids)), "получены чужие или повторяющиеся уведомления")
			}
		}
	})
	scenarioCheck("notification", "N08", "Поток READY/новое уведомление; лимит, отмена, reconnect и работа дольше write_timeout", streamCases)
}
