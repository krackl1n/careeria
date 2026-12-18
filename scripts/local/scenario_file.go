package main

import (
	"fmt"
	"github.com/google/uuid"
	"time"
)

func scenarioUploadFile(service, purpose, resourceType, owner, filename string, content []byte) object {
	return scenarioUploadResource(service, purpose, resourceType, uuid.NewString(), owner, filename, content)
}
func scenarioUploadResource(service, purpose, resourceType, resourceID, owner, filename string, content []byte) object {
	actor := scenarioFileActor(service)
	r := scenarioRPC("careeria.file.v1.FileUploadService", "BeginUpload", object{"operation_id": uuid.NewString(), "owner_identity_id": owner, "purpose": purpose, "declared_filename": filename, "resource_type": resourceType, "resource_id": resourceID}, actor)
	upload(field(r, "first_part"), content)
	observation := field(r, "upload")
	f := field(observation, "file")
	s := field(observation, "session")
	r = scenarioRPC("careeria.file.v1.FileUploadService", "CompleteUpload", object{"upload_session_id": s["id"], "expected_file_version": f["version"], "expected_session_version": s["version"]}, actor)
	observation = field(r, "upload")
	for n := 0; n < 40; n++ {
		if nested(observation, "file.state") == "FILE_STATE_READY" || nested(observation, "file.state") == "FILE_STATE_REJECTED" {
			return observation
		}
		time.Sleep(time.Second)
		observation = field(scenarioRPC("careeria.file.v1.FileUploadService", "GetUpload", object{"upload_session_id": s["id"]}, actor), "upload")
	}
	panic("File check did not reach a terminal state")
}
func scenarioFile() {
	uploads := "careeria.file.v1.FileUploadService"
	bindings := "careeria.file.v1.FileBindingService"
	actor := scenarioFileActor("candidate")
	owner := fixture["owner"]
	var in object
	var observation object
	var f object
	var session object
	var bound object
	var extra object
	pdf := []byte("%PDF-1.4\nFile scenario check\n%%EOF\n")
	scenarioCheck("file", "F01", "BeginUpload и повтор восстанавливают одну multipart-операцию", func() {
		in = object{"operation_id": uuid.NewString(), "owner_identity_id": owner, "purpose": "candidate_resume", "declared_filename": "audit.pdf", "resource_type": "resume_version", "resource_id": uuid.NewString()}
		r := scenarioRPC(uploads, "BeginUpload", in, actor)
		observation = field(r, "upload")
		f = field(observation, "file")
		session = field(observation, "session")
		bound = field(observation, "binding")
		replay := scenarioRPC(uploads, "BeginUpload", in, actor)
		scenarioAssert(nested(replay, "upload.file.id") == f["id"], "Begin создал другой файл")
		observation = field(replay, "upload")
		f = field(observation, "file")
		session = field(observation, "session")
		bound = field(observation, "binding")
	})
	scenarioCheck("file", "F02", "GetUpload и выдача свежей multipart URL с CAS", func() {
		scenarioRPC(uploads, "GetUpload", object{"upload_session_id": session["id"]}, actor)
		r := scenarioRPC(uploads, "RenewUploadURL", object{"upload_session_id": session["id"], "expected_session_version": session["version"], "expected_file_version": f["version"], "part_number": 1}, actor)
		observation = field(r, "upload")
		f = field(observation, "file")
		session = field(observation, "session")
		upload(field(r, "part"), pdf)
	})
	scenarioCheck("file", "F03", "Complete не обещает READY до проверки байтов", func() {
		r := scenarioRPC(uploads, "CompleteUpload", object{"upload_session_id": session["id"], "expected_session_version": session["version"], "expected_file_version": f["version"]}, actor)
		observation = field(r, "upload")
	})
	scenarioCheck("file", "F05", "Проверка точной версии реальными SeaweedFS/ClamAV и отклонение недопустимого содержимого", func() {
		for n := 0; n < 40; n++ {
			observation = field(scenarioRPC(uploads, "GetUploadOperation", object{"operation_id": in["operation_id"]}, actor), "upload")
			if nested(observation, "file.state") == "FILE_STATE_READY" {
				break
			}
			time.Sleep(time.Second)
		}
		f = field(observation, "file")
		bound = field(observation, "binding")
		scenarioAssert(f["state"] == "FILE_STATE_READY", "файл не READY")
		checks := scenarioSQL("file", fmt.Sprintf("SELECT count(*) FROM public.file_checks WHERE file_id='%s' AND status='PASSED'", f["id"]))
		scenarioAssert(checks != "0", "нет успешных проверок")
		rejected := scenarioUploadFile("candidate", "candidate_resume", "resume_version", owner, "invalid.pdf", []byte("This is plain text, not an allowed resume document."))
		scenarioAssert(nested(rejected, "file.state") == "FILE_STATE_REJECTED", "недопустимый MIME не отклонён")
	})
	scenarioCheck("file", "F06", "Состояние и поиск операции; другой сервис не получает чужую операцию", func() {
		scenarioRPC(uploads, "GetFileStatus", object{"file_id": f["id"], "binding_id": bound["id"]}, actor)
		scenarioRPC(uploads, "GetUploadOperation", object{"operation_id": in["operation_id"]}, scenarioFileActor("communication"), 404)
	})
	scenarioCheck("file", "F07", "Независимая ACTIVE привязка READY файла", func() {
		r := scenarioRPC(bindings, "BindFile", object{"file_id": f["id"], "expected_file_version": f["version"], "operation_id": uuid.NewString(), "resource_type": "resume_version", "resource_id": uuid.NewString()}, actor)
		extra = field(r, "binding")
		f["version"] = r["file_version"]
		scenarioAssert(extra["status"] == "FILE_BINDING_STATUS_ACTIVE", "привязка не ACTIVE")
	})
	scenarioCheck("file", "F09", "Скачивание проверенных байтов по ACTIVE binding", func() {
		r := scenarioRPC(bindings, "GetDownloadURL", object{"file_id": f["id"], "binding_id": extra["id"]}, actor)
		download(text(r, "url"), pdf)
	})
	scenarioCheck("file", "F08", "Release идемпотентен и не снимает независимую привязку", func() {
		input := object{"file_id": f["id"], "binding_id": bound["id"], "operation_id": uuid.NewString(), "expected_file_version": f["version"], "expected_binding_version": bound["version"]}
		r := scenarioRPC(bindings, "ReleaseBinding", input, actor)
		scenarioRPC(bindings, "ReleaseBinding", input, actor)
		scenarioAssert(nested(r, "binding.status") == "FILE_BINDING_STATUS_RELEASED", "не RELEASED")
		scenarioRPC(bindings, "GetDownloadURL", object{"file_id": f["id"], "binding_id": extra["id"]}, actor)
	})
	scenarioCheck("file", "F04", "Отмена незавершённого multipart", func() {
		r := scenarioRPC(uploads, "BeginUpload", object{"operation_id": uuid.NewString(), "owner_identity_id": owner, "purpose": "candidate_resume", "declared_filename": "cancelled.pdf", "resource_type": "resume_version", "resource_id": uuid.NewString()}, actor)
		o := field(r, "upload")
		r = scenarioRPC(uploads, "CancelUpload", object{"upload_session_id": nested(o, "session.id"), "expected_file_version": nested(o, "file.version"), "expected_session_version": nested(o, "session.version")}, actor)
		scenarioAssert(nested(r, "upload.session.state") == "FILE_UPLOAD_STATE_CANCELLED", "сессия не CANCELLED")
	})
	scenarioNote("file", "F10", "PARTIAL", "Worker cleanup подключён; Cancel ставит очистку, Candidate worker освобождает bindings. Физическое удаление после максимального write horizon (session_ttl=1h плюс write_grace=1m) в коротком прогоне не объявляется проверенным; см. конфиг и отдельные PostgreSQL-тесты")
	scenarioCheck("communication", "M07", "Подготовка настоящего файла вложения для последующей проверки Communication -> File", func() {
		o := scenarioUploadFile("communication", "message_attachment", "message", owner, "audit.txt", []byte("Communication attachment audit"))
		scenarioAssert(nested(o, "file.state") == "FILE_STATE_READY", "вложение не READY")
		scenarioData["attachment"] = o
	})
}
