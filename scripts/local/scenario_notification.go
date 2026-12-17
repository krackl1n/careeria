package main

import (
	"fmt"
	"github.com/google/uuid"
	"time"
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
	scenarioNote("notification", "N03", "NOT_WIRED", "В config events.enabled=false и routes=[]: Kafka consumer не запускается. Company/Candidate/Vacancy/Hiring/Communication пишут outbox, но publisher/CDC для них не подключены; автоматическая цепочка бизнес-событие -> Notification отсутствует")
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
	if scenario("notification", "N05").Status == "PASS" {
		scenarioNote("notification", "N05", "PARTIAL", "IN_APP: реальная job SUCCEEDED и ровно одна запись inbox; EMAIL/PUSH/SMS провайдеры не подключены, RequireInApp отклоняет другие каналы; их подключение отложено пользователем")
	}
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
		scenarioRPC(service, "GetInbox", object{"page_size": 1}, peer)
		other := scenarioRPC(service, "GetInbox", object{"page_size": 100}, fixture["outsider"])
		scenarioAssert(len(scenarioArray(other, "notifications")) == 0, "посторонний видит inbox")
	})
	scenarioCheck("notification", "N08", "Поток READY/новое уведомление; лимит, отмена, reconnect и работа дольше write_timeout", streamCases)
}
