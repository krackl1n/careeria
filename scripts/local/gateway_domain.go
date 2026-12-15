package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

func expectDomain(service, method, label string, input object, actor string, expected ...int) {
	checkHTTP(methodRoute(service, method), label, input, token(actor, ""), expected, nil)
}
func plus(value any, delta int) string {
	number, err := strconv.Atoi(fmt.Sprint(value))
	must(err)
	return strconv.Itoa(number + delta)
}
func domainCases() {
	owner := fixture["owner"]
	candidate := text(domainState, "candidate")
	profileService := "careeria.candidate.v1.CandidateProfileService"
	queryService := "careeria.candidate.v1.CandidateQueryService"
	checkHTTP(methodRoute(queryService, "GetMyProfile"), "cannot_replace_authenticated_principal", object{}, token(fixture["outsider"], ""), []int{404}, func(request *http.Request) {
		request.Header.Set("x-principal-sub", owner)
		request.Header.Set("grpc-metadata-x-principal-sub", owner)
	})
	current := field(field(rpc(queryService, "GetMyProfile", object{}, owner), "profile"), "profile")
	expectDomain(profileService, "CreateProfile", "profile_already_exists", object{"create_request_id": uuid.NewString(), "details": object{"display_name": "Duplicate local profile"}}, owner, 409)
	expectDomain(profileService, "UpdateProfile", "stale_profile_version", object{"candidate_id": candidate, "expected_version": plus(current["version"], 100), "update_mask": "displayName", "details": object{"display_name": "Stale update"}}, owner, 409)
	expectDomain(profileService, "ArchiveProfile", "archive_stale_version", object{"candidate_id": candidate, "expected_version": plus(current["version"], 100)}, owner, 409)
	expectDomain(profileService, "RestoreProfile", "restore_active_profile_is_idempotent", object{"candidate_id": candidate, "expected_version": current["version"]}, owner, 200)
	expectDomain(profileService, "SetSkills", "skills_limit_exceeded", object{"candidate_id": candidate, "expected_profile_version": current["version"], "skills": oversizedSkills(), "expected_version": "1"}, owner, 400)
	resume := field(domainState, "deleted_resume")
	version := field(domainState, "deleted_version")
	resumeService := "careeria.candidate.v1.ResumeService"
	expectDomain(resumeService, "RenameResume", "rename_deleted_resume", object{"candidate_id": candidate, "expected_profile_version": current["version"], "resume_id": resume["resume_id"], "expected_version": resume["version"], "title": "Cannot rename"}, owner, 400, 404)
	expectDomain(resumeService, "GetResumeDownloadURL", "download_deleted_resume", object{"resume_version_id": version["resume_version_id"]}, owner, 404)
	company := field(domainState, "company")
	companyID := text(company, "id")
	companyService := "careeria.company.v1.CompanyService"
	expectDomain(companyService, "BlockCompany", "stale_company_version", object{"company_id": companyID, "expected_version": plus(company["version"], 100), "reason": "stale test"}, owner, 409)
	blocked := field(rpc(companyService, "BlockCompany", object{"company_id": companyID, "expected_version": company["version"], "reason": "local exception check"}, owner), "company")
	expectDomain(companyService, "BlockCompany", "block_already_blocked_company", object{"company_id": companyID, "expected_version": blocked["version"], "reason": "repeat"}, owner, 400)
	unblocked := field(rpc(companyService, "UnblockCompany", object{"company_id": companyID, "expected_version": blocked["version"], "reason": "local exception check complete"}, owner), "company")
	expectDomain(companyService, "UnblockCompany", "unblock_active_company", object{"company_id": companyID, "expected_version": unblocked["version"]}, owner, 400)
	vacancy := field(domainState, "vacancy")
	vacancyID := text(vacancy, "vacancy_id")
	vacancyService := "careeria.vacancy.v1.VacancyService"
	empty := rpc("careeria.vacancy.v1.VacancyQueryService", "ListCompanyVacancies", object{"company_id": uuid.NewString(), "view": "VACANCY_VIEW_PUBLIC"}, owner)
	vacancies, _ := empty["vacancies"].([]any)
	next, _ := empty["next_page_token"].(string)
	if len(vacancies) != 0 || next != "" {
		panic("unknown public company scope returned vacancies")
	}

	companyPage := rpc("careeria.vacancy.v1.VacancyQueryService", "ListCompanyVacancies", object{"company_id": companyID, "view": "VACANCY_VIEW_COMPANY"}, owner)
	companyVacancies, _ := companyPage["vacancies"].([]any)
	if len(companyVacancies) != 1 {
		panic("company view did not return its draft vacancy")
	}

	expectDomain(vacancyService, "PublishVacancy", "stale_vacancy_version", object{"vacancy_id": vacancyID, "expected_version": plus(vacancy["version"], 100)}, owner, 409)
	expectDomain(vacancyService, "PublishVacancy", "incomplete_draft_cannot_be_published", object{"vacancy_id": vacancyID, "expected_version": vacancy["version"]}, owner, 400)
	updated := rpc(vacancyService, "UpdateVacancyDetails", object{"vacancy_id": vacancyID, "expected_version": vacancy["version"], "update_mask": "description,skills", "description": strings.Repeat("local smoke description ", 4), "skills": []object{{"skill_key": "go", "display_name": "Go"}}}, owner)
	published := rpc(vacancyService, "PublishVacancy", object{"vacancy_id": vacancyID, "expected_version": updated["version"]}, owner)
	archived := rpc(vacancyService, "ArchiveVacancy", object{"vacancy_id": vacancyID, "expected_version": published["version"]}, owner)
	restored := rpc(vacancyService, "RestoreVacancy", object{"vacancy_id": vacancyID, "expected_version": archived["version"]}, owner)
	closed := rpc(vacancyService, "CloseVacancy", object{"vacancy_id": vacancyID, "expected_version": restored["version"]}, owner)
	expectDomain(vacancyService, "RestoreVacancy", "restore_closed_vacancy", object{"vacancy_id": vacancyID, "expected_version": closed["version"]}, owner, 400)
	expectDomain(vacancyService, "PublishVacancy", "publish_without_company_permissions", object{"vacancy_id": vacancyID, "expected_version": closed["version"]}, fixture["outsider"], 403)
	application := text(domainState, "application")
	hiring := "careeria.hiring.v1.ApplicationService"
	expectDomain(hiring, "ChangeStage", "stale_application_version", object{"application_id": application, "expected_version": "99999", "stage": "PIPELINE_STAGE_SCREENING"}, owner, 409)
	expectDomain("careeria.hiring.v1.OfferService", "CreateOffer", "offer_without_completed_interview", object{"application_id": application, "expected_application_version": "1", "compensation": "1000", "currency": "USD", "grade": "local", "expires_at": time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)}, owner, 400)
	conversation := field(domainState, "conversation")
	sent := field(domainState, "sent")
	message := field(field(sent, "message"), "message")
	convoID := text(conversation, "id")
	messaging := "careeria.communication.v1.MessagingService"
	expectDomain(messaging, "SendMessage", "operation_key_reused_with_different_content", object{"conversation_id": convoID, "operation_id": field(sent, "operation")["id"], "expected_conversation_version": sent["conversation_version"], "content": "Different replay"}, owner, 409)
	expectDomain(messaging, "SendMessage", "stale_conversation_version", object{"conversation_id": convoID, "operation_id": uuid.NewString(), "expected_conversation_version": plus(sent["conversation_version"], 100), "content": "stale"}, owner, 409)
	expectDomain(messaging, "SendMessage", "empty_message", object{"conversation_id": convoID, "operation_id": uuid.NewString(), "expected_conversation_version": sent["conversation_version"]}, owner, 400)
	expectDomain(messaging, "EditMessage", "edit_other_users_message", object{"conversation_id": convoID, "message_id": message["id"], "expected_conversation_version": sent["conversation_version"], "expected_message_version": message["version"], "content": "forbidden edit"}, fixture["outsider"], 404)
	expectDomain(messaging, "AddReaction", "unknown_emoji_code", object{"conversation_id": convoID, "message_id": message["id"], "emoji_code": "NOT_CONFIGURED", "expected_conversation_version": sent["conversation_version"]}, owner, 400)
	reacted := rpc(messaging, "AddReaction", object{"conversation_id": convoID, "message_id": message["id"], "emoji_code": "THUMBS_UP", "expected_conversation_version": sent["conversation_version"]}, owner)
	_ = reacted
	expectDomain(messaging, "ListMessages", "conflicting_pagination_directions", object{"conversation_id": convoID, "before_sequence": "1", "after_sequence": "1"}, owner, 400)
	job := field(domainState, "notification")
	notification := "careeria.notification.v1.NotificationService"
	expectDomain(notification, "ScheduleNotification", "unapproved_sender", object{"create_request_id": uuid.NewString(), "recipient_id": fixture["peer"], "template_revision_id": fixture["revision"], "scheduled_at": time.Now().UTC().Format(time.RFC3339)}, fixture["outsider"], 403)
	expectDomain(notification, "CancelNotification", "stale_delivery_job_version", object{"job_id": job["id"], "expected_version": "1"}, owner, 409, 400)
	var identities map[string]string
	must(json.Unmarshal([]byte(env["SERVICE_IDENTITIES"]), &identities))
	fileActor := identities["candidate"]
	uploads := "careeria.file.v1.FileUploadService"
	bindingService := "careeria.file.v1.FileBindingService"
	operation := uuid.NewString()
	resource := uuid.NewString()
	begin := object{"operation_id": operation, "owner_identity_id": owner, "purpose": "candidate_resume", "declared_filename": "local-boundary.pdf", "resource_type": "resume_version", "resource_id": resource}
	upload := field(rpc(uploads, "BeginUpload", begin, fileActor), "upload")
	file := field(upload, "file")
	session := field(upload, "session")
	bound := field(upload, "binding")
	changed := clone(begin)
	changed["declared_filename"] = "different.pdf"
	expectDomain(uploads, "BeginUpload", "upload_operation_key_conflict", changed, fileActor, 409)
	expectDomain(bindingService, "GetDownloadURL", "download_before_ready", object{"file_id": file["id"], "binding_id": bound["id"]}, fileActor, 400)
	expectDomain(uploads, "CompleteUpload", "complete_without_uploaded_parts", object{"upload_session_id": session["id"], "expected_session_version": session["version"], "expected_file_version": file["version"]}, fileActor, 400)
	expectDomain(uploads, "RenewUploadURL", "stale_upload_version", object{"upload_session_id": session["id"], "part_number": 1, "expected_session_version": plus(session["version"], 100), "expected_file_version": file["version"]}, fileActor, 409)
	fresh := field(rpc(uploads, "GetUploadOperation", object{"operation_id": operation}, fileActor), "upload")
	file = field(fresh, "file")
	session = field(fresh, "session")
	cancellation := field(rpc(uploads, "CancelUpload", object{"upload_session_id": session["id"], "expected_session_version": session["version"], "expected_file_version": file["version"]}, fileActor), "upload")
	expectDomain(uploads, "CompleteUpload", "complete_cancelled_upload", object{"upload_session_id": session["id"], "expected_session_version": field(cancellation, "session")["version"], "expected_file_version": field(cancellation, "file")["version"]}, fileActor, 400)
	fmt.Println("Checked business state transitions, CAS, idempotency, hidden resources and file lifecycle")
}

func oversizedSkills() []object {
	skills := make([]object, 101)
	for i := range skills {
		skills[i] = object{"skill_key": fmt.Sprintf("local-skill-%d", i), "display_name": "Local skill"}
	}
	return skills
}
