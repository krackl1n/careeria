package livekit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestIssueAccess(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mismatch bool
		refuse   bool
	}{
		{name: "participant in session room"},
		{name: "different room", mismatch: true},
		{name: "provider unavailable", refuse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, session := uuid.New(), uuid.New()
			room := "assessment-" + session.String()
			key := strings.Repeat("x", 32)
			parse := func(token string) jwt.MapClaims {
				claims := jwt.MapClaims{}
				_, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return []byte(key), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("test-key"))
				if err != nil {
					t.Errorf("signature: %v", err)
				}
				return claims
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/twirp/livekit.RoomService/CreateRoom" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				claims := parse(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
				grant, _ := claims["video"].(map[string]any)
				if grant["roomCreate"] != true {
					t.Error("missing room grant")
				}
				var input struct{ Name string }
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name != room {
					t.Error("unexpected room")
				}
				if tc.refuse {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				if tc.mismatch {
					input.Name = "another"
				}
				_ = json.NewEncoder(w).Encode(input)
			}))
			defer server.Close()
			cfg := Config{APIURL: server.URL, PublicURL: "ws://localhost:7880", APIKey: "test-key", APISecret: key, TokenTTL: time.Minute, Timeout: time.Second, EmptyTimeout: time.Minute}
			client := New(cfg)
			expires := time.Now().UTC().Truncate(time.Second).Add(30 * time.Second)
			access, err := client.IssueAccess(t.Context(), session, actor, expires)
			if tc.refuse || tc.mismatch {
				if err == nil || access.ParticipantToken != "" {
					t.Fatal("unexpected access on room failure")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			claims := parse(access.ParticipantToken)
			video, _ := claims["video"].(map[string]any)
			if claims["sub"] != actor.String() || video["room"] != room || video["roomJoin"] != true || video["canPublishData"] != true || video["roomCreate"] != nil || claims["exp"] != float64(expires.Unix()) {
				t.Fatal("wrong participant, room, privileges or expiry")
			}
		})
	}
}
