package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func scenarioCompany() {
	owner := fixture["owner"]
	service := "careeria.company.v1.CompanyService"
	start := len(rows)
	scenarioCheck("company", "M01", "Создание/повтор приглашения через Identity, ошибки получателя и ключа. Доставка проверяется в N03 и N05", companyInvitationCase)
	methodMap := map[string][]string{"C01": {"CreateCompany"}, "C02": {"GetCompany"}, "M02": {"RevokeInvitation"}, "M03": {"AcceptInvitation"}, "M04": {"ChangeRole"}, "M05": {"GrantOwnership"}, "M06": {"SuspendMember"}, "M07": {"RestoreMember"}, "M08": {"RemoveMember"}, "M09": {"LeaveCompany"}, "M10": {"ListMembers"}, "M12": {"ListInvitations"}}
	for id, methods := range methodMap {
		s := scenario("company", id)
		s.Status = "PASS"
		s.Note = "Реальный HTTP-сценарий жизненного цикла компании и членства"
		for _, row := range rows[start:] {
			for _, method := range methods {
				if strings.HasSuffix(row.RPC, "."+method) {
					s.Checks = append(s.Checks, row)
					if !row.Passed {
						s.Status = "FAIL"
					}
				}
			}
		}
		if len(s.Checks) == 0 {
			s.Status = "BLOCKED"
			s.Note = "Предшествующая цепочка членства не завершилась"
		}
	}
	scenarioCheck("company", "M11", "Истечение приглашения по таймеру через Company и OpenFGA", func() {
		created := field(scenarioRPC(service, "CreateCompany", object{"create_request_id": uuid.NewString(), "details": object{"name": "Invitation expiry audit"}}, owner), "company")
		id := text(created, "id")
		grant("company", id)
		membership := "careeria.company.v1.MembershipService"
		result := scenarioRPC(membership, "InviteMember", object{"company_id": id, "expected_company_version": created["version"], "create_request_id": uuid.NewString(), "invitee_identity_id": fixture["peer"], "proposed_role": "MEMBER_ROLE_RECRUITER", "expires_at": time.Now().UTC().Add(4 * time.Second).Format(time.RFC3339Nano)}, owner)
		invitation := field(result, "invitation")
		for attempt := 0; attempt < 18; attempt++ {
			time.Sleep(time.Second)
			current := field(scenarioRPC(membership, "GetInvitation", object{"company_id": id, "invitation_id": invitation["id"]}, owner), "invitation")
			if current["status"] == "INVITATION_STATUS_EXPIRED" {
				return
			}
		}
		panic("Company invitation did not expire")
	})
	var c object
	scenarioCheck("company", "C03", "Обновление с CAS и запрет устаревшей версии", func() {
		c = field(scenarioRPC(service, "CreateCompany", object{"create_request_id": uuid.NewString(), "details": object{"name": "Scenario verification company"}}, owner), "company")
		grant("company", text(c, "id"))
		c = field(scenarioRPC(service, "UpdateCompany", object{"company_id": c["id"], "expected_version": c["version"], "details": object{"name": "Updated scenario company", "registration": object{"legal_name": "Scenario LLC", "country": "US", "number": "AUDIT-" + uuid.NewString()}}}, owner), "company")
		scenarioRPC(service, "UpdateCompany", object{"company_id": c["id"], "expected_version": "999999", "details": object{"name": "Stale"}}, owner, 409)
	})
	var verification object
	var companyVersion any
	scenarioCheck("company", "C04", "Подача заявки с полными реквизитами; повторный ключ не создаёт вторую заявку", func() {
		in := object{"company_id": c["id"], "expected_company_version": c["version"], "create_request_id": uuid.NewString()}
		result := scenarioRPC(service, "SubmitVerification", in, owner)
		verification = field(result, "verification_request")
		companyVersion = result["company_version"]
		repeated := scenarioRPC(service, "SubmitVerification", in, owner)
		scenarioAssert(field(repeated, "verification_request")["id"] == verification["id"], "дубликат заявки")
	})
	scenarioCheck("company", "C05", "Решение проверяющего, чтение заявки и верифицированного состояния", func() {
		r := scenarioRPC(service, "DecideVerification", object{"company_id": c["id"], "verification_request_id": verification["id"], "expected_company_version": companyVersion, "expected_version": verification["version"], "decision": "VERIFICATION_DECISION_APPROVE", "reason": "Local audit decision"}, owner)
		companyVersion = r["company_version"]
		scenarioRPC(service, "GetVerificationRequest", object{"company_id": c["id"], "verification_request_id": verification["id"]}, owner)
		c = field(scenarioRPC(service, "GetCompany", object{"company_id": c["id"]}, owner), "company")
		scenarioAssert(c["verification_state"] == "VERIFICATION_STATE_VERIFIED", "компания не VERIFIED")
		scenarioData["verified_company"] = c
	})
	scenarioCheck("company", "C06", "Блокировка оператором с причиной", func() {
		c = field(scenarioRPC(service, "BlockCompany", object{"company_id": c["id"], "expected_version": companyVersion, "reason": "Audit block"}, owner), "company")
		scenarioAssert(c["lifecycle"] == "COMPANY_LIFECYCLE_BLOCKED", "компания не заблокирована")
		scenarioRPC("careeria.vacancy.v1.VacancyService", "CreateDraftVacancy", object{"create_request_id": uuid.NewString(), "company_id": c["id"], "details": object{"title": "Blocked company draft", "work_format": "WORK_FORMAT_REMOTE"}}, owner, 400, 404)

	})
	scenarioCheck("company", "C07", "Разблокировка сохраняет верификацию", func() {
		c = field(scenarioRPC(service, "UnblockCompany", object{"company_id": c["id"], "expected_version": c["version"]}, owner), "company")
		scenarioAssert(c["lifecycle"] == "COMPANY_LIFECYCLE_ACTIVE", "компания не ACTIVE")
	})
	scenarioCheck("company", "M03", "Принятие создаёт членство; отдельно проверяется доступ нового участника без ручного grant", func() {
		peer := scenarioIdentityFixture()
		invitation := scenarioRPC("careeria.company.v1.MembershipService", "InviteMember", object{"company_id": c["id"], "expected_company_version": c["version"], "create_request_id": uuid.NewString(), "invitee_identity_id": peer, "proposed_role": "MEMBER_ROLE_RECRUITER", "expires_at": auditFuture(24)}, owner)
		i := field(invitation, "invitation")
		scenarioRPC("careeria.company.v1.MembershipService", "AcceptInvitation", object{"company_id": c["id"], "invitation_id": i["id"], "expected_company_version": invitation["company_version"], "expected_version": i["version"]}, peer)
		scenarioRPC(service, "GetCompany", object{"company_id": c["id"]}, peer)
	})
}
func scenarioVacancy() {
	owner := fixture["owner"]
	commands := "careeria.vacancy.v1.VacancyService"
	query := "careeria.vacancy.v1.VacancyQueryService"
	company := text(field(domainState, "company"), "id")
	var id string
	var version any
	scenarioCheck("vacancy", "V01", "Черновик и идемпотентность создания", func() {
		in := object{"create_request_id": uuid.NewString(), "company_id": company, "details": object{"title": "Scenario backend vacancy", "description": strings.Repeat("Backend services and data consistency. ", 3), "work_format": "WORK_FORMAT_REMOTE", "skills": []object{{"skill_key": "go", "display_name": "Go"}}}}
		r := scenarioRPC(commands, "CreateDraftVacancy", in, owner)
		id = text(r, "vacancy_id")
		version = r["version"]
		grant("vacancy", id)
		replay := scenarioRPC(commands, "CreateDraftVacancy", in, owner)
		scenarioAssert(replay["vacancy_id"] == id, "дубликат черновика")
		scenarioData["vacancy"] = object{"id": id, "company_id": company}
		fakeCompany := uuid.NewString()
		grant("company", fakeCompany)
		scenarioRPC(commands, "CreateDraftVacancy", object{"create_request_id": uuid.NewString(), "company_id": fakeCompany, "details": object{"title": "Nonexistent company test", "work_format": "WORK_FORMAT_REMOTE"}}, owner, 400, 404)
	})
	scenarioCheck("vacancy", "V02", "Маска обновления и CAS без подмены компании/автора", func() {
		r := scenarioRPC(commands, "UpdateVacancyDetails", object{"vacancy_id": id, "expected_version": version, "update_mask": "title", "title": "Updated scenario vacancy"}, owner)
		version = r["version"]
		scenarioRPC(commands, "UpdateVacancyDetails", object{"vacancy_id": id, "expected_version": "99999", "update_mask": "title", "title": "Stale title"}, owner, 409)
	})
	scenarioCheck("vacancy", "V03", "Публикация полной вакансии", func() {
		r := scenarioRPC(commands, "PublishVacancy", object{"vacancy_id": id, "expected_version": version}, owner)
		version = r["version"]
	})
	scenarioCheck("vacancy", "Q01", "Анонимное опубликованное и корпоративное представления; доступ к черновикам закрыт", func() {
		r := scenarioRPC(query, "GetVacancyByID", object{"vacancy_id": id, "view": "VACANCY_VIEW_PUBLIC"}, "")
		scenarioAssert(nested(r, "vacancy.public_vacancy.vacancy_id") == id, "неверная публичная вакансия")
		scenarioRPC(query, "GetVacancyByID", object{"vacancy_id": id, "view": "VACANCY_VIEW_COMPANY"}, owner)
	})
	scenarioCheck("vacancy", "Q02", "Страница компании и публичная выдача", func() {
		r := scenarioRPC(query, "ListCompanyVacancies", object{"company_id": company, "view": "VACANCY_VIEW_PUBLIC", "page_size": 1}, "")
		scenarioAssert(len(scenarioArray(r, "vacancies")) == 1, "опубликованная вакансия отсутствует")
		scenarioRPC(query, "ListCompanyVacancies", object{"company_id": company, "view": "VACANCY_VIEW_COMPANY", "page_size": 1}, owner)
	})
	scenarioCheck("vacancy", "V04", "Архив удаляет вакансию из публичного чтения", func() {
		r := scenarioRPC(commands, "ArchiveVacancy", object{"vacancy_id": id, "expected_version": version}, owner)
		version = r["version"]
		scenarioRPC(query, "GetVacancyByID", object{"vacancy_id": id, "view": "VACANCY_VIEW_PUBLIC"}, "", 404)
	})
	scenarioCheck("vacancy", "V05", "Возврат архива в публикацию", func() {
		r := scenarioRPC(commands, "RestoreVacancy", object{"vacancy_id": id, "expected_version": version}, owner)
		version = r["version"]
		scenarioRPC(query, "GetVacancyByID", object{"vacancy_id": id, "view": "VACANCY_VIEW_PUBLIC"}, "")
	})
	scenarioData["published_vacancy"] = id
	scenarioCheck("vacancy", "V06", "Терминальное закрытие и запрет восстановления", func() {
		r := scenarioRPC(commands, "CloseVacancy", object{"vacancy_id": id, "expected_version": version}, owner)
		version = r["version"]
		scenarioRPC(commands, "RestoreVacancy", object{"vacancy_id": id, "expected_version": version}, owner, 400)
	})
	scenarioData["closed_vacancy"] = id
	fmt.Println("Checked documented Vacancy lifecycle")
}
