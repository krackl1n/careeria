package meeting

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	interview "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

func liveKitTestConfig(target string) LiveKitConfig {
	return LiveKitConfig{APIURL: target, PublicURL: "ws://localhost:7880", APIKey: "test-key", APISecret: strings.Repeat("s", 32), Timeout: time.Second, TokenTTL: 5 * time.Minute, EmptyTimeout: 24 * time.Hour}
}

func TestLiveKitCreateRoom(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		room    string
		success bool
	}{{"created", 200, "interview-test", true}, {"provider outage", 503, "", false}, {"wrong room", 200, "other", false}, {"unauthorized", 401, "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/twirp/livekit.RoomService/CreateRoom" {
					t.Error("wrong path")
				}
				token, err := jwt.Parse(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), func(*jwt.Token) (any, error) { return []byte(strings.Repeat("s", 32)), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("test-key"), jwt.WithExpirationRequired())
				if err != nil || !token.Valid {
					t.Errorf("invalid API token: %v", err)
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["name"] != "interview-test" {
					t.Error("invalid room request")
				}
				w.WriteHeader(tc.status)
				_ = json.NewEncoder(w).Encode(map[string]any{"name": tc.room})
			}))
			defer server.Close()
			client, err := NewLiveKitClient(liveKitTestConfig(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			result, err := client.CreateRoom(t.Context(), "interview-test")
			if (err == nil) != tc.success || (tc.success && result != "ws://localhost:7880") {
				t.Fatalf("result=%s, error=%v", result, err)
			}
		})
	}
}

func TestLiveKitIssueToken(t *testing.T) {
	for _, tc := range []struct {
		name    string
		role    interview.ParticipantRole
		valid   bool
		publish bool
	}{{"candidate", interview.RoleCandidate, true, true}, {"observer", interview.RoleObserver, true, false}, {"unknown", "UNKNOWN", false, false}} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := liveKitTestConfig("http://livekit:7880")
			client, err := NewLiveKitClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			actor := uuid.New()
			value, err := client.IssueToken(context.Background(), "room", actor, tc.role)
			if (err == nil) != tc.valid {
				t.Fatalf("error=%v", err)
			}
			if err != nil {
				return
			}
			parsed, err := jwt.Parse(value, func(*jwt.Token) (any, error) { return []byte(cfg.APISecret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(cfg.APIKey), jwt.WithSubject(actor.String()), jwt.WithExpirationRequired())
			if err != nil {
				t.Fatal(err)
			}
			claims := parsed.Claims.(jwt.MapClaims)
			grant := claims["video"].(map[string]any)
			if grant["room"] != "room" || grant["roomJoin"] != true || grant["canPublish"] != tc.publish || grant["roomAdmin"] != nil || grant["roomCreate"] != nil {
				t.Fatal("incorrect least privilege grant")
			}
		})
	}
}

func TestLiveKitEndRoom(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		success bool
	}{{"deleted", 200, true}, {"already absent", 404, true}, {"unavailable", 503, false}} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/twirp/livekit.RoomService/DeleteRoom" {
					t.Error("wrong path")
				}
				w.WriteHeader(tc.status)
			}))
			defer server.Close()
			client, _ := NewLiveKitClient(liveKitTestConfig(server.URL))
			if err := client.EndRoom(t.Context(), "room"); (err == nil) != tc.success {
				t.Fatalf("error=%v", err)
			}
		})
	}
}
