package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	validate "github.com/envoyproxy/protoc-gen-validate/validate"
	"github.com/google/uuid"
	policy "github.com/krackl1n/careeria/contracts/gen/authentication/policy/v1"
	"google.golang.org/genproto/googleapis/api/annotations"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

func required(route httpRoute) bool {
	return policy.MethodAuthenticationPolicies["/"+string(route.Method.Parent().FullName())+"/"+string(route.Method.Name())] != policy.AuthenticationPolicy_AUTHENTICATION_POLICY_PUBLIC
}
func rules(field protoreflect.FieldDescriptor) *validate.FieldRules {
	options := field.Options().(*descriptorpb.FieldOptions)
	if proto.HasExtension(options, validate.E_Rules) {
		return proto.GetExtension(options, validate.E_Rules).(*validate.FieldRules)
	}
	return &validate.FieldRules{}
}
func allRoutes() []httpRoute {
	routes := []httpRoute{}
	protoregistry.GlobalFiles.RangeFiles(func(file protoreflect.FileDescriptor) bool {
		if !strings.HasPrefix(string(file.Package()), "careeria.") || strings.Contains(string(file.Package()), ".admin.") {
			return true
		}
		services := file.Services()
		for i := 0; i < services.Len(); i++ {
			methods := services.Get(i).Methods()
			for j := 0; j < methods.Len(); j++ {
				method := methods.Get(j)
				options := method.Options().(*descriptorpb.MethodOptions)
				if !proto.HasExtension(options, annotations.E_Http) {
					continue
				}
				rule := proto.GetExtension(options, annotations.E_Http).(*annotations.HttpRule)
				routes = append(routes, binding(method, rule))
				for _, additional := range rule.AdditionalBindings {
					routes = append(routes, binding(method, additional))
				}
			}
		}
		return true
	})
	sort.Slice(routes, func(i, j int) bool { return routes[i].RPC+routes[i].Verb < routes[j].RPC+routes[j].Verb })
	return routes
}
func validString(field protoreflect.FieldDescriptor) string {
	r := rules(field).GetString_()
	name := string(field.Name())
	if r != nil && r.GetUuid() {
		return uuid.NewString()
	}
	value := "local-exception-check"
	switch {
	case strings.Contains(name, "email"):
		value = "local-check@example.invalid"
	case strings.Contains(name, "password"):
		value = "Local-check-password-123!"
	case strings.Contains(name, "phone"):
		value = "+79000000000"
	case strings.Contains(name, "uri") || strings.Contains(name, "url"):
		value = "https://example.invalid/callback"
	case name == "purpose":
		value = "candidate_resume"
	case name == "resource_type":
		value = "resume_version"
	case strings.Contains(name, "filename"):
		value = "local-check.pdf"
	case strings.Contains(name, "mime_type"):
		value = "application/pdf"
	case name == "timezone":
		value = "Europe/Moscow"
	case name == "locale" || name == "language":
		value = "en"
	case name == "currency":
		value = "USD"
	case name == "minimum":
		value = "1.00"
	case name == "maximum":
		value = "2.00"
	case name == "code":
		value = "000000"
	case name == "scope":
		value = "openid"
	case name == "page_token":
		value = ""
	case name == "country_code" || name == "country":
		value = "US"
	case name == "criterion_key":
		value = "quality"
	case name == "algorithm_version":
		value = "v1"
	case name == "emoji_code":
		value = "THUMBS_UP"
	case name == "code_verifier" || name == "code_challenge":
		value = strings.Repeat("a", 43)
	case strings.Contains(name, "sha256") || strings.Contains(name, "checksum"):
		value = strings.Repeat("a", 64)
	case name == "registration_number" || name == "tax_id":
		value = "1234567890"
	}
	if r != nil {
		if r.Const != nil {
			return r.GetConst()
		}
		if len(r.In) > 0 {
			return r.In[0]
		}
		if r.GetUri() {
			value = "https://example.invalid/resource"
		}
		if r.GetEmail() {
			value = "local-check@example.invalid"
		}
		if r.GetMinLen() > uint64(len(value)) {
			value = strings.Repeat("a", int(r.GetMinLen()))
		}
		if r.MaxLen != nil && uint64(len(value)) > r.GetMaxLen() {
			value = value[:r.GetMaxLen()]
		}
	}
	return value
}
func generatedMessage(message protoreflect.MessageDescriptor, depth int) object {
	if depth > 5 {
		return object{}
	}
	if message.FullName() == "google.protobuf.Timestamp" {
		return object{}
	}
	values := object{}
	seen := map[protoreflect.FullName]bool{}
	for i := 0; i < message.Fields().Len(); i++ {
		field := message.Fields().Get(i)
		if field.Name() == "after_sequence" {
			continue
		}
		if one := field.ContainingOneof(); one != nil && !one.IsSynthetic() {
			if seen[one.FullName()] {
				continue
			}
			seen[one.FullName()] = true
		}
		if field.IsMap() {
			continue
		}
		var value any
		switch field.Kind() {
		case protoreflect.StringKind:
			value = validString(field)
		case protoreflect.BoolKind:
			value = true
		case protoreflect.Int32Kind, protoreflect.Int64Kind, protoreflect.Uint32Kind, protoreflect.Uint64Kind, protoreflect.Sint32Kind, protoreflect.Sint64Kind, protoreflect.Fixed32Kind, protoreflect.Fixed64Kind, protoreflect.Sfixed32Kind, protoreflect.Sfixed64Kind:
			value = 1
			if minimum := rules(field).GetUint32().GetGte(); minimum > 1 {
				value = minimum
			}
			if field.Name() == "year" {
				value = 2020
			}
		case protoreflect.FloatKind, protoreflect.DoubleKind:
			value = 1
		case protoreflect.BytesKind:
			value = "YQ=="
		case protoreflect.EnumKind:
			enumeration := field.Enum()
			rule := rules(field).GetEnum()
			selected := protoreflect.EnumNumber(0)
			for n := 0; n < enumeration.Values().Len(); n++ {
				candidate := enumeration.Values().Get(n)
				number := int32(candidate.Number())
				allowed := number != 0
				if rule != nil {
					if len(rule.In) > 0 {
						allowed = false
						for _, v := range rule.In {
							if v == number {
								allowed = true
							}
						}
					}
					for _, v := range rule.NotIn {
						if v == number {
							allowed = false
						}
					}
				}
				if allowed {
					selected = candidate.Number()
					break
				}
			}
			if name := string(field.Name()); name == "role" {
				for n := 0; n < enumeration.Values().Len(); n++ {
					candidate := enumeration.Values().Get(n)
					if strings.Contains(string(candidate.Name()), "RECRUITER") {
						selected = candidate.Number()
					}
				}
			}
			value = string(enumeration.Values().ByNumber(selected).Name())
		case protoreflect.MessageKind:
			switch field.Message().FullName() {
			case "google.protobuf.Timestamp":
				value = time.Now().UTC().Format(time.RFC3339)
			case "google.protobuf.Duration":
				value = "1s"
			case "google.protobuf.FieldMask":
				if strings.Contains(string(message.FullName()), "Profile") {
					value = "displayName"
				} else {
					value = "title"
				}
			default:
				value = generatedMessage(field.Message(), depth+1)
			}
		default:
			continue
		}
		if field.IsList() {
			minimum := uint64(0)
			if r := rules(field).GetRepeated(); r != nil {
				minimum = r.GetMinItems()
			}
			if minimum == 0 {
				continue
			}
			items := make([]any, minimum)
			for j := range items {
				items[j] = value
				if field.Kind() == protoreflect.StringKind && rules(field).GetRepeated().GetItems().GetString_().GetUuid() {
					items[j] = uuid.NewString()
				}
			}
			value = items
		}
		values[string(field.Name())] = value
	}
	return values
}
func uuidField(message protoreflect.MessageDescriptor, prefix string, depth int) string {
	if depth > 4 {
		return ""
	}
	for i := 0; i < message.Fields().Len(); i++ {
		field := message.Fields().Get(i)
		if field.IsList() || field.IsMap() {
			continue
		}
		name := string(field.Name())
		if prefix != "" {
			name = prefix + "." + name
		}
		if rules(field).GetString_().GetUuid() {
			return name
		}
		if field.Kind() == protoreflect.MessageKind {
			if path := uuidField(field.Message(), name, depth+1); path != "" {
				return path
			}
		}
	}
	return ""
}
func clone(values object) object {
	raw, _ := json.Marshal(values)
	out := object{}
	must(json.Unmarshal(raw, &out))
	return out
}
func change(values object, path string, value any) {
	parts := strings.Split(path, ".")
	for _, part := range parts[:len(parts)-1] {
		next, ok := values[part].(map[string]any)
		if !ok {
			next = object{}
			values[part] = next
		}
		values = next
	}
	values[parts[len(parts)-1]] = value
}
func requiredBody(route httpRoute) bool {
	if route.Body == "" {
		return false
	}
	bound := map[string]bool{}
	for _, match := range routePattern.FindAllStringSubmatch(route.Path, -1) {
		bound[match[1]] = true
	}
	fields := route.Method.Input().Fields()
	for i := 0; i < fields.Len(); i++ {
		field := fields.Get(i)
		if bound[string(field.Name())] {
			continue
		}
		r := rules(field)
		if s := r.GetString_(); s != nil && !s.GetIgnoreEmpty() && (s.GetUuid() || s.GetMinLen() > 0) {
			return true
		}
		if m := r.GetMessage(); m != nil && m.GetRequired() {
			return true
		}
		if n := r.GetInt64(); n != nil && n.Gt != nil && n.GetGt() >= 0 {
			return true
		}
		if r.GetRepeated().GetMinItems() > 0 {
			return true
		}
	}
	return false
}
func checkHTTP(route httpRoute, name string, input object, bearer string, expected []int, mutate func(*http.Request)) {
	request, err := requestFor(route, input, bearer)
	if err != nil {
		rows = append(rows, resultRow{RPC: route.RPC, Verb: route.Verb, Path: route.Path, Case: name, Expected: expected, Reason: "test_input: " + err.Error()})
		return
	}
	if mutate != nil {
		mutate(request)
	}
	actual, result, err := execute(request, route.Method.IsStreamingServer())
	if err != nil {
		result = object{"error": object{"code": err.Error()}}
	}
	record(route, name, expected, actual, result)
	if !rows[len(rows)-1].Passed {
		fmt.Printf("FAIL %s %s expected=%v actual=%d reason=%s\n", route.RPC, name, expected, actual, reason(result))
	}
	time.Sleep(160 * time.Millisecond)
}
func writeReport(routes []httpRoute) {
	must(os.MkdirAll(".local", 0700))
	raw, err := json.MarshalIndent(rows, "", "  ")
	must(err)
	must(os.WriteFile(".local/gateway-exceptions.json", raw, 0600))
	file, err := os.Create(".local/gateway-exceptions.csv")
	must(err)
	writer := csv.NewWriter(file)
	must(writer.Write([]string{"rpc", "method", "route", "case", "expected_http", "actual_http", "passed", "reason"}))
	failed := 0
	for _, row := range rows {
		if !row.Passed {
			failed++
		}
		must(writer.Write([]string{row.RPC, row.Verb, row.Path, row.Case, fmt.Sprint(row.Expected), strconv.Itoa(row.Actual), strconv.FormatBool(row.Passed), row.Reason}))
	}
	writer.Flush()
	must(writer.Error())
	must(file.Close())
	var report strings.Builder
	coverage := map[string]bool{}
	for _, row := range rows {
		coverage[row.RPC+row.Verb+row.Path] = true
	}
	fmt.Fprintf(&report, "Checked HTTP bindings: %d / %d.\n\n", len(coverage), len(routes))
	fmt.Fprintf(&report, "# Gateway exception checks\n\nHTTP bindings: %d. Checks: %d. Failed: %d.\n\n| RPC | HTTP route | checks | failed |\n|---|---|---:|---:|\n", len(routes), len(rows), failed)
	for _, route := range routes {
		checks, failures := 0, 0
		for _, row := range rows {
			if row.RPC == route.RPC && row.Verb == route.Verb && row.Path == route.Path {
				checks++
				if !row.Passed {
					failures++
				}
			}
		}
		fmt.Fprintf(&report, "| %s | `%s %s` | %d | %d |\n", route.RPC, route.Verb, route.Path, checks, failures)
	}
	must(os.WriteFile(".local/gateway-exceptions.md", []byte(report.String()), 0600))
	fmt.Printf("HTTP bindings=%d checks=%d failed=%d\n", len(routes), len(rows), failed)
	if failed > 0 {
		panic("Gateway exception checks failed; see .local/gateway-exceptions.csv")
	}
}
func runMatrix() {
	initialize()
	routes := allRoutes()
	defer func() {
		if failure := recover(); failure != nil {
			writeReportOnFailure(routes)
			panic(failure)
		}
	}()
	run()
	domainCases()
	companyInvitationCase()
	companyIdentityFailureCases()
	streamCases()
	for i, route := range routes {
		input := generatedMessage(route.Method.Input(), 0)
		owner := token(fixture["owner"], "")
		checkHTTP(route, "expired_token", input, token(fixture["owner"], "expired"), []int{401}, nil)
		checkHTTP(route, "invalid_signature", input, token(fixture["owner"], "invalid_signature"), []int{401}, nil)
		checkHTTP(route, "wrong_issuer", input, token(fixture["owner"], "wrong_issuer"), []int{401}, nil)
		checkHTTP(route, "wrong_audience", input, token(fixture["owner"], "wrong_audience"), []int{401}, nil)
		checkHTTP(route, "duplicate_authorization", input, owner, []int{401}, func(request *http.Request) { request.Header.Add("Authorization", "Bearer invalid") })
		if required(route) {
			checkHTTP(route, "missing_authentication", input, "", []int{401}, nil)
			checkHTTP(route, "forged_principal_without_token", input, "", []int{401}, func(request *http.Request) {
				request.Header.Set("x-principal-sub", fixture["owner"])
				request.Header.Set("grpc-metadata-x-principal-sub", fixture["owner"])
			})
		}
		if path := uuidField(route.Method.Input(), "", 0); path != "" {
			invalid := clone(input)
			change(invalid, path, "not-a-uuid")
			checkHTTP(route, "invalid_uuid", invalid, owner, []int{400}, nil)
		}
		if path, value := invalidBoundary(route.Method.Input(), "", 0); path != "" {
			invalid := clone(input)
			change(invalid, path, value)
			checkHTTP(route, "invalid_field_boundary", invalid, owner, []int{400}, nil)
		}
		if route.Body != "" {
			checkHTTP(route, "malformed_json", input, owner, []int{400}, func(request *http.Request) {
				request.Body = io.NopCloser(strings.NewReader("{"))
				request.ContentLength = 1
			})
		}
		if requiredBody(route) {
			checkHTTP(route, "missing_required_body_fields", input, owner, []int{400}, func(request *http.Request) {
				request.Body = io.NopCloser(bytes.NewBufferString("{}"))
				request.ContentLength = 2
			})
		}
		if strings.Contains(route.RPC, ".file.") {
			checkHTTP(route, "end_user_is_not_file_service", input, owner, []int{403}, nil)
		}
		name := string(route.Method.Name())
		uuidPath := uuidField(route.Method.Input(), "", 0)
		if uuidPath != "" && !strings.HasPrefix(name, "Create") && !strings.HasPrefix(name, "Begin") && !strings.HasPrefix(name, "Schedule") && !strings.HasPrefix(name, "Apply") && !strings.HasPrefix(name, "Register") {
			lookup := clone(input)
			if strings.Contains(route.RPC, ".vacancy.") && route.Method.Input().Fields().ByName("view") != nil {
				lookup["view"] = "VACANCY_VIEW_COMPANY"
			}
			bearer := owner
			allowed := []int{403, 404}
			if strings.Contains(route.RPC, ".file.") {
				var identities map[string]string
				must(json.Unmarshal([]byte(env["SERVICE_IDENTITIES"]), &identities))
				bearer = token(identities["candidate"], "")
			}
			if strings.Contains(route.RPC, ".identity.") {
				allowed = []int{400, 404}
			}
			checkHTTP(route, "unknown_or_inaccessible_resource", lookup, bearer, allowed, nil)
		}
		if i%10 == 0 {
			fmt.Printf("Checked %d/%d HTTP bindings\n", i+1, len(routes))
		}
	}
	outageCases()
	writeReport(routes)
}
func writeReportOnFailure(routes []httpRoute) {
	raw, _ := json.MarshalIndent(rows, "", "  ")
	_ = os.WriteFile(".local/gateway-exceptions.json", raw, 0600)
}

func preflight() {
	initialize()
	for _, route := range allRoutes() {
		input := generatedMessage(route.Method.Input(), 0)
		kind, err := protoregistry.GlobalTypes.FindMessageByName(route.Method.Input().FullName())
		must(err)
		message := kind.New().Interface()
		raw, _ := json.Marshal(input)
		if err := protojson.Unmarshal(raw, message); err != nil {
			fmt.Println(route.RPC, err)
			continue
		}
		if validator, ok := message.(interface{ ValidateAll() error }); ok {
			if err := validator.ValidateAll(); err != nil {
				fmt.Println(route.RPC, err)
			}
		}
	}
}

func invalidBoundary(message protoreflect.MessageDescriptor, prefix string, depth int) (string, any) {
	if depth > 3 {
		return "", nil
	}
	fields := message.Fields()
	for i := 0; i < fields.Len(); i++ {
		field := fields.Get(i)
		if field.IsList() || field.IsMap() || field.ContainingOneof() != nil {
			continue
		}
		path := prefix + string(field.Name())
		rule := rules(field)
		if field.Kind() == protoreflect.EnumKind && rule.GetEnum() != nil {
			return path, 99999
		}
		if n := rule.GetInt32(); n != nil && n.Lte != nil {
			return path, n.GetLte() + 1
		}
		if n := rule.GetUint32(); n != nil && n.Lte != nil {
			return path, n.GetLte() + 1
		}
		if text := rule.GetString_(); text != nil && text.GetMaxLen() > 0 && text.GetMaxLen() < 10000 {
			return path, strings.Repeat("x", int(text.GetMaxLen())+1)
		}
		if field.Kind() == protoreflect.MessageKind {
			if nested, value := invalidBoundary(field.Message(), path+".", depth+1); nested != "" {
				return nested, value
			}
		}
	}
	return "", nil
}
