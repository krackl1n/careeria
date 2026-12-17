package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/google/uuid"
)

func inactiveInvitationRecipients() map[string]string {
	recipients := map[string]string{}
	values := []string{}
	for _, state := range []string{"pending", "disabled", "deleted"} {
		id := uuid.NewString()
		recipients[state] = id
		status, deleted := state, "NULL"
		if state == "deleted" {
			deleted = "NOW()"
		}
		values = append(values, fmt.Sprintf("('%s','%s',NOW(),NOW(),%s)", id, status, deleted))
	}
	command := exec.Command("docker", "compose", "-f", "docker-compose.local.yaml", "exec", "-T", "postgres", "psql", "-v", "ON_ERROR_STOP=1", "-U", setting("POSTGRES_USER", "careeria"), "-d", "identity")
	command.Stdin = strings.NewReader("INSERT INTO public.identities(id,status,created_at,updated_at,deleted_at) VALUES " + strings.Join(values, ",") + ";")
	if output, err := command.CombinedOutput(); err != nil {
		panic(fmt.Errorf("seed inactive identity fixtures: %w: %s", err, output))
	}
	return recipients
}

func companyInvitationCase() {
	owner := fixture["owner"]
	companies := "careeria.company.v1.CompanyService"
	membership := "careeria.company.v1.MembershipService"
	created := field(rpc(companies, "CreateCompany", object{"create_request_id": uuid.NewString(), "details": object{"name": "Local invitation integration check", "description": "Local exception fixture"}}, owner), "company")
	id := text(created, "id")
	grant("company", id)
	companyVersion := created["version"]
	input := object{"company_id": id, "expected_company_version": companyVersion, "create_request_id": uuid.NewString(), "invitee_identity_id": fixture["peer"], "proposed_role": "MEMBER_ROLE_RECRUITER", "expires_at": time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)}
	recipients := inactiveInvitationRecipients()
	recipients["unknown"] = uuid.NewString()
	for _, state := range []string{"unknown", "pending", "disabled", "deleted"} {
		invalid := clone(input)
		invalid["invitee_identity_id"] = recipients[state]
		invalid["create_request_id"] = uuid.NewString()
		expectDomain(membership, "InviteMember", "invite_"+state+"_identity", invalid, owner, 404)
	}
	current := field(rpc(companies, "GetCompany", object{"company_id": id}, owner), "company")
	if current["version"] != companyVersion {
		panic("rejected invitation changed company version")
	}
	denied := clone(input)
	expectDomain(membership, "InviteMember", "invite_without_company_membership", denied, fixture["outsider"], 403)
	ownerRole := clone(input)
	ownerRole["proposed_role"] = "MEMBER_ROLE_OWNER"
	expectDomain(membership, "InviteMember", "invite_cannot_grant_ownership", ownerRole, owner, 400)
	invited := rpc(membership, "InviteMember", input, owner)
	invitation := field(invited, "invitation")
	companyVersion = invited["company_version"]
	replay := rpc(membership, "InviteMember", input, owner)
	if text(field(replay, "invitation"), "id") != text(invitation, "id") || replay["company_version"] != companyVersion {
		panic("invitation creation replay changed identity or company version")
	}
	changed := clone(input)
	changed["proposed_role"] = "MEMBER_ROLE_ADMIN"
	expectDomain(membership, "InviteMember", "invitation_key_reused_with_different_input", changed, owner, 409)
	duplicate := clone(input)
	duplicate["create_request_id"] = uuid.NewString()
	duplicate["expected_company_version"] = companyVersion
	expectDomain(membership, "InviteMember", "duplicate_pending_invitation", duplicate, owner, 400)
	rpc(membership, "GetInvitation", object{"company_id": id, "invitation_id": invitation["id"]}, fixture["peer"])
	accept := object{"company_id": id, "invitation_id": invitation["id"], "expected_company_version": companyVersion, "expected_version": invitation["version"]}
	expectDomain(membership, "AcceptInvitation", "another_identity_cannot_accept", accept, fixture["outsider"], 403)
	stale := clone(accept)
	stale["expected_version"] = "999999"
	expectDomain(membership, "AcceptInvitation", "stale_invitation_version", stale, fixture["peer"], 409)
	accepted := rpc(membership, "AcceptInvitation", accept, fixture["peer"])
	member := field(accepted, "member")
	companyVersion = accepted["company_version"]
	if text(member, "status") != "MEMBER_STATUS_ACTIVE" || text(member, "identity_id") != fixture["peer"] {
		panic("accepted invitation did not activate its recipient")
	}
	replay = rpc(membership, "AcceptInvitation", accept, fixture["peer"])
	if text(field(replay, "member"), "id") != text(member, "id") || replay["company_version"] != companyVersion {
		panic("acceptance replay changed membership or company version")
	}
	for _, method := range []string{"ChangeRole", "SuspendMember", "RestoreMember", "RemoveMember"} {
		target := object{"company_id": id, "member_id": member["id"], "expected_company_version": companyVersion, "expected_version": member["version"]}
		if method == "ChangeRole" {
			target["role"] = "MEMBER_ROLE_ADMIN"
		}
		result := rpc(membership, method, target, owner)
		member = field(result, "member")
		companyVersion = result["company_version"]
	}
	expectDomain(membership, "RestoreMember", "removed_membership_requires_new_invitation", object{"company_id": id, "member_id": member["id"], "expected_company_version": companyVersion, "expected_version": member["version"]}, owner, 400)
	rejoin := clone(input)
	rejoin["create_request_id"] = uuid.NewString()
	rejoin["expected_company_version"] = companyVersion
	invited = rpc(membership, "InviteMember", rejoin, owner)
	invitation = field(invited, "invitation")
	accept = object{"company_id": id, "invitation_id": invitation["id"], "expected_company_version": invited["company_version"], "expected_version": invitation["version"]}
	accepted = rpc(membership, "AcceptInvitation", accept, fixture["peer"])
	if text(field(accepted, "member"), "id") != text(member, "id") {
		panic("rejoining created a duplicate membership")
	}
	member = field(accepted, "member")
	companyVersion = accepted["company_version"]
	ownership := rpc(membership, "GrantOwnership", object{"company_id": id, "member_id": member["id"], "expected_company_version": companyVersion, "expected_version": member["version"]}, owner)
	member = field(ownership, "member")
	companyVersion = ownership["company_version"]
	left := rpc(membership, "LeaveCompany", object{"company_id": id, "expected_company_version": companyVersion, "expected_member_version": member["version"]}, fixture["peer"])
	companyVersion = left["company_version"]
	replay = rpc(membership, "AcceptInvitation", accept, fixture["peer"])
	if text(field(replay, "member"), "status") != "MEMBER_STATUS_REMOVED" || replay["company_version"] != companyVersion {
		panic("acceptance replay resurrected removed membership")
	}
	listInput := object{"company_id": id, "statuses": []string{"MEMBER_STATUS_ACTIVE"}, "page_size": 100}
	members := rpc(membership, "ListMembers", listInput, owner)
	active, _ := members["members"].([]any)
	if len(active) != 1 {
		panic("membership lifecycle did not retain exactly one active owner")
	}
	ownerMember := active[0].(map[string]any)
	expectDomain(membership, "LeaveCompany", "last_owner_cannot_leave", object{"company_id": id, "expected_company_version": companyVersion, "expected_member_version": ownerMember["version"]}, owner, 400)
	revokedInput := clone(input)
	revokedInput["create_request_id"] = uuid.NewString()
	revokedInput["expected_company_version"] = companyVersion
	revokedInput["invitee_identity_id"] = fixture["outsider"]
	pending := rpc(membership, "InviteMember", revokedInput, owner)
	invitation = field(pending, "invitation")
	revoked := rpc(membership, "RevokeInvitation", object{"company_id": id, "invitation_id": invitation["id"], "expected_company_version": pending["company_version"], "expected_version": invitation["version"]}, owner)
	companyVersion = revoked["company_version"]
	expectDomain(membership, "AcceptInvitation", "revoked_invitation_cannot_be_accepted", object{"company_id": id, "invitation_id": invitation["id"], "expected_company_version": companyVersion, "expected_version": field(revoked, "invitation")["version"]}, fixture["outsider"], 400)
	rpc(membership, "ListInvitations", object{"company_id": id, "statuses": []string{"INVITATION_STATUS_PENDING", "INVITATION_STATUS_ACCEPTED", "INVITATION_STATUS_REVOKED"}, "page_size": 100}, owner)
	domainState["invitation_company"] = object{"id": id, "version": companyVersion, "replay": input}
	fmt.Println("Checked Company -> Identity gRPC, invitation creation/acceptance/replay, inactive recipients and membership lifecycle")
}

func companyInvitationReport() {
	initialize()
	companyInvitationCase()
	companyIdentityFailureCases()
	raw, err := json.MarshalIndent(rows, "", "  ")
	must(err)
	must(os.WriteFile(".local/company-invitation-check.json", raw, 0600))
	for _, row := range rows {
		if !row.Passed {
			panic("Company invitation checks failed")
		}
	}
	fmt.Printf("Company invitation checks=%d failed=0\n", len(rows))
}

func companyIdentityFailureCases() {
	data := field(domainState, "invitation_company")
	id := text(data, "id")
	membership := "careeria.company.v1.MembershipService"
	route := methodRoute(membership, "InviteMember")
	owner := fixture["owner"]
	original := field(data, "replay")
	fresh := clone(original)
	fresh["create_request_id"] = uuid.NewString()
	fresh["expected_company_version"] = data["version"]
	fresh["invitee_identity_id"] = fixture["outsider"]
	for _, test := range []struct {
		name     string
		action   string
		restore  string
		expected []int
	}{
		{name: "identity_rpc_timeout", action: "pause", restore: "unpause", expected: []int{504}},
		{name: "identity_service_unavailable", action: "stop", restore: "start", expected: []int{503, 504}},
	} {
		rpc("careeria.company.v1.CompanyService", "GetCompany", object{"company_id": id}, owner)
		func() {
			composeAction(test.action, "identity")
			defer composeAction(test.restore, "identity")
			checkHTTP(route, test.name, fresh, token(owner, ""), test.expected, nil)
			rpc(membership, "InviteMember", original, owner)
		}()
		probe := clone(fresh)
		probe["invitee_identity_id"] = uuid.NewString()
		ready := false
		for attempt := 0; attempt < 30; attempt++ {
			request, err := requestFor(route, probe, token(owner, ""))
			must(err)
			actual, body, err := execute(request, false)
			must(err)
			if actual == 404 {
				record(route, test.name+"_recovered", []int{404}, actual, body)
				ready = true
				break
			}
			if actual != 503 && actual != 504 {
				record(route, test.name+"_recovered", []int{404}, actual, body)
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		if !ready {
			panic("Company identity connection did not recover")
		}
		current := field(rpc("careeria.company.v1.CompanyService", "GetCompany", object{"company_id": id}, owner), "company")
		if current["version"] != data["version"] {
			panic("Identity outage changed Company state")
		}
	}
	pending := rpc(membership, "InviteMember", fresh, owner)
	invitation := field(pending, "invitation")
	rpc(membership, "RevokeInvitation", object{"company_id": id, "invitation_id": invitation["id"], "expected_company_version": pending["company_version"], "expected_version": invitation["version"]}, owner)
	fmt.Println("Checked Identity timeout/unavailability, retry without dependency lookup, recovery and no partial Company writes")
}
