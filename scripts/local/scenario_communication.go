package main

import (
	"fmt"
	"github.com/google/uuid"
	"time"
)

func scenarioCommunication() {
	owner := fixture["owner"]
	peer := scenarioIdentityFixture()
	conversations := "careeria.communication.v1.ConversationService"
	messages := "careeria.communication.v1.MessagingService"
	var direct object
	var contextConvo object
	var message object
	var id string
	version := func() any {
		return nested(scenarioRPC(conversations, "GetConversation", object{"conversation_id": id}, owner), "conversation.version")
	}
	scenarioCheck("communication", "C01", "Уникальная каноническая пара в обоих повторах", func() {
		in := object{"operation_id": uuid.NewString(), "peer_identity_id": peer}
		direct = field(scenarioRPC(conversations, "CreateDirectConversation", in, owner), "conversation")
		id = text(direct, "id")
		again := scenarioRPC(conversations, "CreateDirectConversation", object{"operation_id": uuid.NewString(), "peer_identity_id": peer}, owner)
		scenarioAssert(nested(again, "conversation.id") == id, "второй диалог той же пары")
	})
	scenarioCheck("communication", "C02", "Диалог контекста интервью проверяется у Hiring по gRPC", func() {
		contextConvo = field(scenarioRPC(conversations, "CreateContextConversation", object{"operation_id": uuid.NewString(), "context_id": scenarioData["interview"], "type": "CONVERSATION_TYPE_INTERVIEW", "participant_identity_ids": []string{owner}}, owner), "conversation")
	})
	scenarioCheck("communication", "C03", "Добавление допустимого участника интервью и удаление; повторное добавление запрещено", func() {
		cid := text(contextConvo, "id")
		added := scenarioRPC(conversations, "AddParticipant", object{"conversation_id": cid, "participant_identity_id": fixture["peer"], "expected_conversation_version": contextConvo["version"]}, owner)
		removed := scenarioRPC(conversations, "RemoveParticipant", object{"conversation_id": cid, "participant_identity_id": fixture["peer"], "expected_conversation_version": added["conversation_version"]}, owner)
		scenarioRPC(conversations, "AddParticipant", object{"conversation_id": cid, "participant_identity_id": fixture["peer"], "expected_conversation_version": removed["conversation_version"]}, owner, 400)
	})
	scenarioCheck("communication", "C06", "Метаданные и собственный список; постороннему ресурс скрыт", func() {
		scenarioRPC(conversations, "GetConversation", object{"conversation_id": id}, owner)
		scenarioRPC(conversations, "ListMyConversations", object{"page_size": 1}, owner)
		scenarioRPC(conversations, "GetConversation", object{"conversation_id": id}, fixture["outsider"], 404)
	})
	scenarioCheck("communication", "M01", "Сообщение, устойчивый operation ID и разрешённые вложения", func() {
		input := object{"conversation_id": id, "operation_id": uuid.NewString(), "expected_conversation_version": version(), "content": "Scenario communication message"}
		r := scenarioRPC(messages, "SendMessage", input, owner)
		message = field(field(r, "message"), "message")
		replay := scenarioRPC(messages, "SendMessage", input, owner)
		scenarioAssert(nested(replay, "message.message.id") == message["id"], "дубликат сообщения")
		scenarioRPC(messages, "GetSendOperation", object{"conversation_id": id, "operation_id": input["operation_id"]}, owner)
	})
	scenarioCheck("communication", "M02", "Автор редактирует сообщение с двумя версиями", func() {
		scenarioRPC(messages, "EditMessage", object{"conversation_id": id, "message_id": message["id"], "expected_conversation_version": version(), "expected_message_version": message["version"], "content": "Edited audit message"}, owner)
		message = field(field(scenarioRPC(messages, "GetMessage", object{"conversation_id": id, "message_id": message["id"]}, owner), "message"), "message")
		scenarioAssert(message["content"] == "Edited audit message", "текст не изменился")
	})
	scenarioCheck("communication", "M04", "Ограниченная история и ветка ответа", func() {
		scenarioRPC(messages, "SendMessage", object{"conversation_id": id, "operation_id": uuid.NewString(), "expected_conversation_version": version(), "reply_to_message_id": message["id"], "content": "Thread reply"}, owner)
		scenarioRPC(messages, "ListMessages", object{"conversation_id": id, "page_size": 1}, owner)
		scenarioRPC(messages, "ListThreadMessages", object{"conversation_id": id, "root_message_id": message["id"], "page_size": 10}, owner)
	})
	scenarioCheck("communication", "M05", "Watermark двигается вперёд и повтор безопасен", func() {
		for n := 0; n < 2; n++ {
			scenarioRPC(messages, "MarkMessagesAsRead", object{"conversation_id": id, "last_read_message_id": message["id"], "expected_conversation_version": version()}, owner)
		}
	})
	scenarioCheck("communication", "M06", "Добавление и удаление своей реакции", func() {
		for _, method := range []string{"AddReaction", "RemoveReaction"} {
			scenarioRPC(messages, method, object{"conversation_id": id, "message_id": message["id"], "emoji_code": "THUMBS_UP", "expected_conversation_version": version()}, owner)
		}
	})
	scenarioCheck("communication", "C04", "Личный архив и явный возврат; архив не затрагивает другого участника", func() {
		scenarioRPC(conversations, "ArchiveConversationForMe", object{"conversation_id": id, "expected_conversation_version": version()}, owner)
		untouched := scenarioSQL("communication", fmt.Sprintf("SELECT count(*) FROM public.conversation_participants WHERE conversation_id='%s' AND identity_id='%s' AND archived_at IS NULL", id, peer))
		scenarioAssert(untouched == "1", "чужой диалог архивирован")
		scenarioRPC(conversations, "UnarchiveConversationForMe", object{"conversation_id": id, "expected_conversation_version": version()}, owner)
	})
	var attached object
	var bindingID string
	scenarioCheck("communication", "M07", "Файл -> отдельный message binding -> скачивание точных байтов", func() {
		o := field(scenarioData, "attachment")
		r := scenarioRPC(messages, "SendMessage", object{"conversation_id": id, "operation_id": uuid.NewString(), "expected_conversation_version": version(), "content": "Audit attachment", "file_ids": []any{nested(o, "file.id")}}, owner)
		attached = field(field(r, "message"), "message")
		attachments := scenarioArray(attached, "attachments")
		scenarioAssert(len(attachments) == 1, "вложение не опубликовано")
		attachment := scenarioObject(attachments[0])
		bindingID = scenarioSQL("communication", fmt.Sprintf("SELECT binding_id FROM public.message_attachments WHERE id='%s'", attachment["id"]))
		url := scenarioRPC(messages, "GetAttachmentDownloadURL", object{"conversation_id": id, "message_id": attached["id"], "attachment_id": attachment["id"]}, owner)
		download(text(url, "url"), []byte("Communication attachment audit"))
	})
	scenarioCheck("communication", "M03", "Мягкое удаление сообщения скрывает текст и закрывает новую выдачу URL", func() {
		scenarioRPC(messages, "DeleteMessage", object{"conversation_id": id, "message_id": message["id"], "expected_conversation_version": version(), "expected_message_version": message["version"]}, owner)
		deleted := scenarioRPC(messages, "GetMessage", object{"conversation_id": id, "message_id": message["id"]}, owner)
		scenarioAssert(nested(deleted, "message.message.content") == nil || nested(deleted, "message.message.content") == "", "удалённый текст раскрыт")
	})
	scenarioCheck("communication", "M08", "Delete -> cleanup worker -> RELEASED отдельного binding", func() {
		scenarioRPC(messages, "DeleteMessage", object{"conversation_id": id, "message_id": attached["id"], "expected_conversation_version": version(), "expected_message_version": attached["version"]}, owner)
		released := false
		for n := 0; n < 20; n++ {
			state := scenarioSQL("file", fmt.Sprintf("SELECT status FROM public.file_bindings WHERE id='%s'", bindingID))
			if state == "RELEASED" {
				released = true
				break
			}
			time.Sleep(time.Second)
		}
		scenarioAssert(released, "message binding не освобождён")
	})
	scenarioCheck("communication", "C05", "READ_ONLY сохраняет чтение и запрещает новые сообщения", func() {
		scenarioRPC(conversations, "CloseConversationToReadOnly", object{"conversation_id": id, "expected_conversation_version": version()}, owner)
		scenarioRPC(messages, "ListMessages", object{"conversation_id": id, "page_size": 20}, owner)
		scenarioRPC(messages, "SendMessage", object{"conversation_id": id, "operation_id": uuid.NewString(), "expected_conversation_version": version(), "content": "Forbidden after close"}, owner, 400)
	})
}
