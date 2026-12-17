package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

type httpRoute struct {
	RPC    string
	Method protoreflect.MethodDescriptor
	Verb   string
	Path   string
	Body   string
}
type resultRow struct {
	RPC      string `json:"rpc"`
	Verb     string `json:"verb"`
	Path     string `json:"path"`
	Case     string `json:"case"`
	Expected []int  `json:"expected"`
	Actual   int    `json:"actual"`
	Passed   bool   `json:"passed"`
	Reason   string `json:"reason,omitempty"`
}

var rows []resultRow
var routePattern = regexp.MustCompile(`\{([^}=]+)(?:=[^}]+)?\}`)
var bearerTokens = map[string]string{}

func token(subject, variant string) string {
	key := subject + variant
	if cached := bearerTokens[key]; cached != "" {
		return cached
	}
	raw, err := os.ReadFile("services/identity/configs/access-token-signing-key.pem")
	must(err)
	block, _ := pem.Decode(raw)
	if block == nil {
		panic("local signing key is not PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	must(err)
	private, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		panic("local signing key is not Ed25519")
	}
	now := time.Now()
	issued, expires := now.Add(-time.Minute), now.Add(time.Hour)
	issuer := "http://localhost:8080"
	audience := []string{"careeria-api"}
	if variant == "expired" {
		issued = now.Add(-2 * time.Hour)
		expires = now.Add(-time.Hour)
	}
	if variant == "wrong_issuer" {
		issuer = "https://invalid.example"
	}
	if variant == "wrong_audience" {
		audience = []string{"invalid-audience"}
	}
	header, _ := json.Marshal(object{"alg": "EdDSA", "typ": "at+jwt", "kid": "identity-local-1"})
	claims, _ := json.Marshal(object{"iss": issuer, "aud": audience, "sub": subject, "iat": issued.Unix(), "exp": expires.Unix(), "jti": uuid.NewString()})
	part := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	signature := ed25519.Sign(private, []byte(part))
	if variant == "invalid_signature" {
		signature[0] ^= 1
	}
	signed := part + "." + base64.RawURLEncoding.EncodeToString(signature)
	bearerTokens[key] = signed
	return signed
}
func binding(method protoreflect.MethodDescriptor, rule *annotations.HttpRule) httpRoute {
	route := httpRoute{RPC: string(method.FullName()), Method: method, Body: rule.Body}
	switch pattern := rule.Pattern.(type) {
	case *annotations.HttpRule_Get:
		route.Verb = "GET"
		route.Path = pattern.Get
	case *annotations.HttpRule_Post:
		route.Verb = "POST"
		route.Path = pattern.Post
	case *annotations.HttpRule_Put:
		route.Verb = "PUT"
		route.Path = pattern.Put
	case *annotations.HttpRule_Patch:
		route.Verb = "PATCH"
		route.Path = pattern.Patch
	case *annotations.HttpRule_Delete:
		route.Verb = "DELETE"
		route.Path = pattern.Delete
	}
	return route
}
func methodRoute(service, method string) httpRoute {
	descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName(service))
	must(err)
	rpc := descriptor.(protoreflect.ServiceDescriptor).Methods().ByName(protoreflect.Name(method))
	if rpc == nil {
		panic("unknown RPC " + service + "/" + method)
	}
	options := rpc.Options().(*descriptorpb.MethodOptions)
	if !proto.HasExtension(options, annotations.E_Http) {
		panic("RPC has no HTTP binding: " + service + "/" + method)
	}
	return binding(rpc, proto.GetExtension(options, annotations.E_Http).(*annotations.HttpRule))
}
func nested(in object, path string) any {
	var current any = in
	for _, key := range strings.Split(path, ".") {
		value, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = value[key]
	}
	return current
}
func requestFor(route httpRoute, input object, bearer string) (*http.Request, error) {
	message := dynamicpb.NewMessage(route.Method.Input())
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	if err := protojson.Unmarshal(raw, message); err != nil {
		return nil, err
	}
	raw, err = (protojson.MarshalOptions{UseProtoNames: true}).Marshal(message)
	if err != nil {
		return nil, err
	}
	body := object{}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	bound := map[string]bool{}
	path := routePattern.ReplaceAllStringFunc(route.Path, func(part string) string {
		key := routePattern.FindStringSubmatch(part)[1]
		bound[key] = true
		value := nested(body, key)
		if value == nil {
			return "missing"
		}
		return url.PathEscape(fmt.Sprint(value))
	})
	query := url.Values{}
	var payload []byte
	if route.Body == "*" {
		payload = raw
	} else {
		if route.Body != "" {
			payload, err = json.Marshal(nested(body, route.Body))
			if err != nil {
				return nil, err
			}
		}
		var add func(object, string)
		add = func(values object, prefix string) {
			for key, value := range values {
				field := key
				if prefix != "" {
					field = prefix + "." + key
				}
				if bound[field] || field == route.Body {
					continue
				}
				switch typed := value.(type) {
				case map[string]any:
					add(typed, field)
				case []any:
					for _, item := range typed {
						query.Add(field, fmt.Sprint(item))
					}
				default:
					query.Set(field, fmt.Sprint(value))
				}
			}
		}
		add(body, "")
	}
	endpoint := "http://127.0.0.1:" + setting("GATEWAY_HTTP_PUBLISHED_PORT", "8080") + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	request, err := http.NewRequestWithContext(context.Background(), route.Verb, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}
	return request, nil
}
func execute(request *http.Request, stream bool) (int, object, error) {
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return 0, nil, fmt.Errorf("HTTP request failed: %s %s", request.Method, request.URL.Path)
	}
	defer response.Body.Close()
	var raw []byte
	if stream && response.StatusCode == 200 {
		line, err := bufio.NewReader(response.Body).ReadBytes('\n')
		if err != nil {
			return response.StatusCode, nil, fmt.Errorf("stream did not produce first frame")
		}
		raw = line
	} else {
		raw, err = io.ReadAll(io.LimitReader(response.Body, 1<<20))
		if err != nil {
			return response.StatusCode, nil, err
		}
	}
	result := object{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &result); err != nil {
			return response.StatusCode, object{}, nil
		}
	}
	return response.StatusCode, result, nil
}
func gatewayCall(service, method string, input object, actor string) (object, error) {
	route := methodRoute(service, method)
	bearer := ""
	if actor != "" {
		bearer = token(actor, "")
	}
	request, err := requestFor(route, input, bearer)
	if err != nil {
		return nil, err
	}
	code, result, err := execute(request, route.Method.IsStreamingServer())
	if err != nil {
		return nil, err
	}
	expected := []int{200}
	if actor == "" && required(route) {
		expected = []int{401}
	}
	if actor == fixture["outsider"] && method == "GetConversation" {
		expected = []int{404}
	}
	record(route, "business_scenario", expected, code, result)
	if code >= 200 && code < 300 {
		if route.Method.IsStreamingServer() {
			if envelope, ok := result["result"].(map[string]any); ok {
				result = envelope
			}
		}
		encoded, err := json.Marshal(result)
		if err != nil {
			return nil, err
		}
		responseType, err := protoregistry.GlobalTypes.FindMessageByName(route.Method.Output().FullName())
		if err != nil {
			return nil, err
		}
		decoded := responseType.New().Interface()
		if err := protojson.Unmarshal(encoded, decoded); err != nil {
			return nil, fmt.Errorf("decode Gateway response %s: %w", route.RPC, err)
		}
		encoded, err = (protojson.MarshalOptions{UseProtoNames: true}).Marshal(decoded)
		if err != nil {
			return nil, err
		}
		canonical := object{}
		if err := json.Unmarshal(encoded, &canonical); err != nil {
			return nil, err
		}
		return canonical, nil
	}
	grpcCode := map[int]codes.Code{400: codes.InvalidArgument, 401: codes.Unauthenticated, 403: codes.PermissionDenied, 404: codes.NotFound, 409: codes.Aborted, 412: codes.FailedPrecondition, 429: codes.ResourceExhausted, 500: codes.Internal, 503: codes.Unavailable, 504: codes.DeadlineExceeded}[code]
	return nil, fmt.Errorf("%s/%s HTTP %d: %w", service, method, code, status.Error(grpcCode, reason(result)))
}
func reason(result object) string {
	if err, ok := result["error"].(map[string]any); ok {
		if code, ok := err["code"].(string); ok {
			return code
		}
		if code, ok := err["code"].(float64); ok {
			return "grpc_" + codes.Code(code).String()
		}
	}
	if code, ok := result["error"].(string); ok {
		return code
	}
	return ""
}
func record(route httpRoute, name string, expected []int, actual int, result object) {
	passed := false
	for _, value := range expected {
		if actual == value {
			passed = true
		}
	}
	rows = append(rows, resultRow{RPC: route.RPC, Verb: route.Verb, Path: route.Path, Case: name, Expected: expected, Actual: actual, Passed: passed, Reason: reason(result)})
}
