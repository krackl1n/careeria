package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/dynamicpb"

	_ "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/identity/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
)

type object = map[string]any

var httpClient = &http.Client{Timeout: 15 * time.Second}

func setting(key, fallback string) string {
	if value := env[key]; value != "" {
		return value
	}
	return fallback
}
func fgaURL() string { return "http://127.0.0.1:" + setting("OPENFGA_HTTP_PUBLISHED_PORT", "18081") }

var env map[string]string
var domainState = object{}
var fixture map[string]string
var connections = map[string]*grpc.ClientConn{}
var ports = map[string]string{"identity": "50052", "hiring": "50053", "vacancy": "50054", "candidate": "50055", "file": "50056", "company": "50057", "notification": "50058", "communication": "50059", "assessment": "50060"}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func field(value object, key string) object {
	v, ok := value[key].(map[string]any)
	if !ok {
		panic(fmt.Errorf("response has no object %s", key))
	}
	return v
}
func text(value object, key string) string {
	v, ok := value[key].(string)
	if !ok {
		panic(fmt.Errorf("response has no string %s", key))
	}
	return v
}
func call(service, method string, input object, actor string) (object, error) {
	if !strings.Contains(service, ".admin.") {
		return gatewayCall(service, method, input, actor)
	}
	parts := strings.Split(service, ".")
	kind := parts[1]
	conn := connections[kind]
	if conn == nil {
		var err error
		conn, err = grpc.NewClient("127.0.0.1:"+ports[kind], grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			return nil, err
		}
		connections[kind] = conn
	}
	descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName(service))
	if err != nil {
		return nil, err
	}
	rpc := descriptor.(protoreflect.ServiceDescriptor).Methods().ByName(protoreflect.Name(method))
	if rpc == nil {
		return nil, fmt.Errorf("RPC %s/%s does not exist", service, method)
	}
	request, response := dynamicpb.NewMessage(rpc.Input()), dynamicpb.NewMessage(rpc.Output())
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	if err := protojson.Unmarshal(raw, request); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if actor != "" {
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor))
	}
	if err := conn.Invoke(ctx, "/"+service+"/"+method, request, response, grpc.WaitForReady(true)); err != nil {
		return nil, fmt.Errorf("%s/%s: %w", service, method, err)
	}
	raw, err = (protojson.MarshalOptions{UseProtoNames: true}).Marshal(response)
	if err != nil {
		return nil, err
	}
	result := object{}
	err = json.Unmarshal(raw, &result)
	return result, err
}
func rpc(service, method string, input object, actor string) object {
	result, err := call(service, method, input, actor)
	must(err)
	return result
}
func grant(kind, id string) {
	grantActor(kind, id, fixture["owner"], "")
}
func grantActor(kind, id, actor, relation string) {
	raw, err := os.ReadFile("deploy/openfga/local-model.json")
	must(err)
	var model struct {
		Types []struct {
			Type      string         `json:"type"`
			Relations map[string]any `json:"relations"`
		} `json:"type_definitions"`
	}
	must(json.Unmarshal(raw, &model))
	raw, err = json.Marshal(object{"tuple_key": object{"user": "user:" + actor, "object": kind + ":" + id}, "page_size": 100})
	must(err)
	existingRequest, err := http.NewRequest("POST", fgaURL()+"/stores/"+env["OPENFGA_STORE_ID"]+"/read", bytes.NewReader(raw))
	must(err)
	existingRequest.Header.Set("Content-Type", "application/json")
	existingResponse, err := (&http.Client{Timeout: 5 * time.Second}).Do(existingRequest)
	must(err)
	if existingResponse.StatusCode != 200 {
		_ = existingResponse.Body.Close()
		panic(fmt.Errorf("OpenFGA fixture read failed: HTTP %d", existingResponse.StatusCode))
	}
	var found struct {
		Tuples []struct {
			Key struct {
				Relation string `json:"relation"`
			} `json:"key"`
		} `json:"tuples"`
	}
	must(json.NewDecoder(existingResponse.Body).Decode(&found))
	_ = existingResponse.Body.Close()
	existing := map[string]bool{}
	for _, tuple := range found.Tuples {
		existing[tuple.Key.Relation] = true
	}
	keys := []object{}
	for _, item := range model.Types {
		if item.Type == kind {
			for permission := range item.Relations {
				if existing[permission] || relation != "" && permission != relation {
					continue
				}
				keys = append(keys, object{"user": "user:" + actor, "relation": permission, "object": kind + ":" + id})
			}
		}
	}
	if len(keys) == 0 {
		return
	}
	raw, err = json.Marshal(object{"writes": object{"tuple_keys": keys}, "authorization_model_id": env["OPENFGA_AUTHORIZATION_MODEL_ID"]})
	must(err)
	request, err := http.NewRequest("POST", fgaURL()+"/stores/"+env["OPENFGA_STORE_ID"]+"/write", bytes.NewReader(raw))
	must(err)
	request.Header.Set("Content-Type", "application/json")
	response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
	must(err)
	defer response.Body.Close()
	if response.StatusCode != 200 {
		panic(fmt.Errorf("OpenFGA fixture grants failed: HTTP %d", response.StatusCode))
	}
}
func upload(in object, content []byte) {
	request, err := http.NewRequest(text(in, "method"), text(in, "url"), bytes.NewReader(content))
	must(err)
	if headers, ok := in["headers"].(map[string]any); ok {
		for key, value := range headers {
			request.Header.Set(key, value.(string))
		}
	}
	response, err := (&http.Client{Timeout: 15 * time.Second}).Do(request)
	if err != nil {
		panic(fmt.Errorf("object storage upload failed"))
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		panic(fmt.Errorf("object storage upload: HTTP %d", response.StatusCode))
	}
}
func download(url string, expected []byte) {
	response, err := (&http.Client{Timeout: 15 * time.Second}).Get(url)
	if err != nil {
		panic(fmt.Errorf("object storage download failed"))
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	must(err)
	if response.StatusCode != 200 || !bytes.Equal(raw, expected) {
		panic(fmt.Errorf("object storage download differs"))
	}
}
func pass(name string) { fmt.Println("PASS " + name) }
func initialize() {
	raw, err := os.ReadFile(".env")
	must(err)
	env = map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			env[key] = value
		}
	}
	for kind, port := range ports {
		ports[kind] = setting(strings.ToUpper(kind)+"_GRPC_PUBLISHED_PORT", port)
	}
	raw, err = os.ReadFile(".local/fixtures.json")
	must(err)
	must(json.Unmarshal(raw, &fixture))
}
func waitForServices() {
	pending := map[string]string{"api-gateway": setting("GATEWAY_HTTP_PUBLISHED_PORT", "8080")}
	for name, port := range ports {
		pending[name] = port
	}
	deadline := time.Now().Add(time.Minute)
	for len(pending) > 0 {
		for name, port := range pending {
			conn, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 500*time.Millisecond)
			if err == nil {
				_ = conn.Close()
				delete(pending, name)
			}
		}
		if len(pending) == 0 {
			return
		}
		if time.Now().After(deadline) {
			panic(fmt.Errorf("local services are not listening: %v", pending))
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func run() {
	initialize()
	waitForServices()
	gatewayURL := "http://127.0.0.1:" + setting("GATEWAY_HTTP_PUBLISHED_PORT", "8080")
	owner, peer := fixture["owner"], fixture["peer"]
	rpc("careeria.identity.admin.v1.SigningKeyAdminService", "CreateSigningKey", object{}, "")
	oidc := rpc("careeria.identity.v1.IdentityMetadataService", "GetOpenIDConfiguration", object{}, "")
	if text(oidc, "issuer") == "" {
		panic("Identity issuer mismatch")
	}
	pass("Identity gRPC and signing key")
	response, err := httpClient.Get(gatewayURL + "/.well-known/openid-configuration")
	must(err)
	_ = response.Body.Close()
	if response.StatusCode != 200 {
		panic(fmt.Errorf("Gateway OIDC: %d", response.StatusCode))
	}
	userinfoEndpoint, err := url.Parse(text(oidc, "userinfo_endpoint"))
	must(err)
	userinfo, err := httpClient.Get(gatewayURL + userinfoEndpoint.Path)
	must(err)
	_ = userinfo.Body.Close()
	if userinfo.StatusCode != 401 {
		panic(fmt.Errorf("Gateway authentication guard: HTTP %d", userinfo.StatusCode))
	}
	pass("Gateway HTTP -> Identity gRPC and authentication guard")
	grant("platform", "careeria")
	existingProfile, lookupErr := call("careeria.candidate.v1.CandidateQueryService", "GetMyProfile", object{}, owner)
	var profile object
	if status.Code(lookupErr) == codes.NotFound {
		created := rpc("careeria.candidate.v1.CandidateProfileService", "CreateProfile", object{"create_request_id": uuid.NewString(), "details": object{"display_name": "Local smoke candidate", "timezone": "Europe/Moscow"}}, owner)
		profile = field(created, "profile")
	} else {
		must(lookupErr)
		profile = field(field(existingProfile, "profile"), "profile")
	}
	candidate := text(profile, "candidate_id")
	_, err = call("careeria.candidate.v1.CandidateQueryService", "GetMyProfile", object{}, "")
	if status.Code(err) != codes.Unauthenticated {
		panic(fmt.Errorf("Candidate authentication guard failed: %v", err))
	}
	domainState["candidate"] = candidate
	pass("Candidate create/read profile and authentication guard")
	companyResult := rpc("careeria.company.v1.CompanyService", "CreateCompany", object{"create_request_id": uuid.NewString(), "details": object{"name": "Local smoke company", "description": "Local integration check"}}, owner)
	company := text(field(companyResult, "company"), "id")
	domainState["company"] = field(companyResult, "company")
	grant("company", company)
	rpc("careeria.company.v1.CompanyService", "GetCompany", object{"company_id": company}, owner)
	pass("Company create/read")
	templates := "careeria.assessment.v1.AssessmentTemplateService"
	createdTemplate := rpc(templates, "CreateTemplate", object{"company_id": company, "create_request_id": uuid.NewString(), "title": "Smoke assessment"}, owner)
	templateID := text(field(createdTemplate, "template"), "id")
	storedTemplate := rpc(templates, "GetTemplate", object{"template_id": templateID}, owner)
	if text(field(storedTemplate, "template"), "id") != templateID {
		panic("assessment template mismatch")
	}
	pass("Assessment template create/read via Gateway")
	vacancyResult := rpc("careeria.vacancy.v1.VacancyService", "CreateDraftVacancy", object{"create_request_id": uuid.NewString(), "company_id": company, "details": object{"title": "Local smoke vacancy", "description": "Integration check", "work_format": "WORK_FORMAT_REMOTE"}}, owner)
	vacancy := text(vacancyResult, "vacancy_id")
	domainState["vacancy"] = vacancyResult
	grant("vacancy", vacancy)
	pass("Vacancy draft creation")
	grant("candidate", candidate)
	hiringCompanyResult := rpc("careeria.company.v1.CompanyService", "CreateCompany", object{"create_request_id": uuid.NewString(), "details": object{"name": "Local hiring smoke company"}}, owner)
	hiringCompany := text(field(hiringCompanyResult, "company"), "id")
	domainState["hiring_company"] = hiringCompany
	grant("company", hiringCompany)
	hiringDraft := rpc("careeria.vacancy.v1.VacancyService", "CreateDraftVacancy", object{"create_request_id": uuid.NewString(), "company_id": hiringCompany, "details": object{"title": "Published hiring smoke vacancy", "description": strings.Repeat("Backend integration systems. ", 4), "work_format": "WORK_FORMAT_REMOTE", "skills": []object{{"skill_key": "go", "display_name": "Go"}}}}, owner)
	hiringVacancy := text(hiringDraft, "vacancy_id")
	grant("vacancy", hiringVacancy)
	rpc("careeria.vacancy.v1.VacancyService", "PublishVacancy", object{"vacancy_id": hiringVacancy, "expected_version": hiringDraft["version"]}, owner)
	applied := rpc("careeria.hiring.v1.ApplicationService", "ApplyVacancy", object{"vacancy_id": hiringVacancy, "candidate_id": candidate}, owner)
	application := text(applied, "application_id")
	domainState["application"] = application
	grant("application", application)
	rpc("careeria.hiring.v1.ApplicationService", "GetApplication", object{"application_id": application}, owner)
	pass("Hiring apply/read application")
	direct := rpc("careeria.communication.v1.ConversationService", "CreateDirectConversation", object{"operation_id": uuid.NewString(), "peer_identity_id": peer}, owner)
	conversation := field(direct, "conversation")
	domainState["conversation"] = conversation
	conversationID := text(conversation, "id")
	sent := rpc("careeria.communication.v1.MessagingService", "SendMessage", object{"conversation_id": conversationID, "operation_id": uuid.NewString(), "expected_conversation_version": conversation["version"], "content": "Local smoke message"}, owner)
	domainState["sent"] = sent
	if text(field(field(sent, "message"), "message"), "content") != "Local smoke message" {
		panic("message differs")
	}
	_, err = call("careeria.communication.v1.ConversationService", "GetConversation", object{"conversation_id": conversationID}, fixture["outsider"])
	if status.Code(err) != codes.NotFound {
		panic(fmt.Errorf("outsider guard failed: %v", err))
	}
	pass("Communication send/read and access denial")
	rpc("careeria.communication.v1.ConversationService", "CreateContextConversation", object{"operation_id": uuid.NewString(), "context_id": application, "type": "CONVERSATION_TYPE_APPLICATION", "participant_identity_ids": []string{owner}}, owner)
	pass("Communication -> Hiring context check")
	scheduled := rpc("careeria.notification.v1.NotificationService", "ScheduleNotification", object{"create_request_id": uuid.NewString(), "recipient_id": peer, "template_revision_id": fixture["revision"], "scheduled_at": time.Now().UTC().Format(time.RFC3339)}, owner)
	domainState["notification"] = field(scheduled, "job")
	delivered := false
	for attempt := 0; attempt < 30; attempt++ {
		inbox := rpc("careeria.notification.v1.NotificationService", "GetInbox", object{"page_size": 20}, peer)
		raw, _ := json.Marshal(inbox)
		if strings.Contains(string(raw), text(field(scheduled, "job"), "id")) {
			delivered = true
			break
		}
		time.Sleep(time.Second)
	}
	if !delivered {
		panic("notification was not delivered to IN_APP")
	}
	pass("Notification schedule -> worker -> inbox")
	content := []byte("%PDF-1.4\nLocal integration smoke check\n%%EOF\n")
	begun := rpc("careeria.candidate.v1.ResumeService", "BeginResumeUpload", object{"candidate_id": candidate, "expected_profile_version": profile["version"], "operation_id": uuid.NewString(), "title": "Local smoke resume", "language": "en", "original_filename": "local-smoke.pdf"}, owner)
	upload(field(begun, "upload"), content)
	resume := field(begun, "resume")
	version := field(begun, "resume_version")
	profileVersion := begun["profile_version"]
	ready := false
	for attempt := 0; attempt < 40; attempt++ {
		completed := rpc("careeria.candidate.v1.ResumeService", "CompleteResumeUpload", object{"candidate_id": candidate, "expected_profile_version": profileVersion, "resume_version_id": version["resume_version_id"], "expected_version": version["version"]}, owner)
		resume = field(completed, "resume")
		version = field(completed, "resume_version")
		profileVersion = completed["profile_version"]
		if text(version, "status") == "RESUME_VERSION_STATUS_READY" {
			ready = true
			break
		}
		time.Sleep(time.Second)
	}
	if !ready {
		panic("resume antivirus check did not reach READY")
	}
	urlResult := rpc("careeria.candidate.v1.ResumeService", "GetResumeDownloadURL", object{"resume_version_id": version["resume_version_id"]}, owner)
	download(text(urlResult, "url"), content)
	pass("Candidate -> File -> MinIO -> ClamAV -> READY -> download")
	currentOwn := field(rpc("careeria.candidate.v1.CandidateQueryService", "GetMyProfile", object{}, owner), "profile")
	preference := field(currentOwn, "resume_preference")
	deletedResumeResult := rpc("careeria.candidate.v1.ResumeService", "DeleteResume", object{"candidate_id": candidate, "expected_profile_version": field(currentOwn, "profile")["version"], "resume_id": resume["resume_id"], "expected_version": resume["version"], "expected_preference_version": preference["version"]}, owner)
	var identities map[string]string
	must(json.Unmarshal([]byte(env["SERVICE_IDENTITIES"]), &identities))
	released := false
	for attempt := 0; attempt < 15; attempt++ {
		observed := rpc("careeria.file.v1.FileUploadService", "GetUploadOperation", object{"operation_id": version["operation_id"]}, identities["candidate"])
		if text(field(field(observed, "upload"), "binding"), "status") == "FILE_BINDING_STATUS_RELEASED" {
			released = true
			break
		}
		time.Sleep(time.Second)
	}
	if !released {
		panic("candidate cleanup worker did not release File binding")
	}
	domainState["deleted_resume"] = field(deletedResumeResult, "resume")
	domainState["deleted_version"] = version
	pass("Candidate delete -> cleanup worker -> File binding release")

	for key, defaultPort := range map[string]string{"GATEWAY_METRICS_PUBLISHED_PORT": "9090", "HIRING_METRICS_PUBLISHED_PORT": "9093", "CANDIDATE_METRICS_PUBLISHED_PORT": "9095", "FILE_METRICS_PUBLISHED_PORT": "9096", "COMPANY_METRICS_PUBLISHED_PORT": "9097", "NOTIFICATION_METRICS_PUBLISHED_PORT": "9098", "COMMUNICATION_METRICS_PUBLISHED_PORT": "9099", "ASSESSMENT_METRICS_PUBLISHED_PORT": "9100"} {
		port := setting(key, defaultPort)
		response, err := httpClient.Get("http://127.0.0.1:" + port + "/metrics")
		must(err)
		_ = response.Body.Close()
		if response.StatusCode != 200 {
			panic(fmt.Errorf("metrics :%s returned %d", port, response.StatusCode))
		}
	}
	pass("Metrics endpoints")
}
func main() {
	defer func() {
		for _, conn := range connections {
			_ = conn.Close()
		}
		if failure := recover(); failure != nil {
			fmt.Fprintln(os.Stderr, "FAIL", failure)
			os.Exit(1)
		}
	}()
	if len(os.Args) > 1 && os.Args[1] == "--web-client" {
		registerWebClient()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--scenario-report" {
		scenarioLoadReport()
		scenarioReports()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--scenario-cleanup" {
		scenarioCleanupAudit()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--scenarios" {
		runScenarioAudit()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--company-invitation" {
		companyInvitationReport()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--outages" {
		initialize()
		outageCases()
		writeReport(allRoutes())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--stream" {
		initialize()
		streamCases()
		writeReport(allRoutes())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--domain" {
		run()
		domainCases()
		writeReport(allRoutes())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--preflight" {
		preflight()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--exceptions" {
		runMatrix()
	} else {
		run()
	}
}
