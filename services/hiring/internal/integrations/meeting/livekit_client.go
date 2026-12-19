package meeting

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	interview "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

type LiveKitConfig struct {
	APIURL       string
	PublicURL    string
	APIKey       string
	APISecret    string
	Timeout      time.Duration
	TokenTTL     time.Duration
	EmptyTimeout time.Duration
}

func (c LiveKitConfig) Validate() error {
	for _, value := range []string{c.APIURL, c.PublicURL} {
		u, err := url.Parse(value)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "ws" && u.Scheme != "wss") {
			return fmt.Errorf("valid LiveKit API and public URLs are required")
		}
	}
	api, _ := url.Parse(c.APIURL)
	if api.Scheme != "http" && api.Scheme != "https" {
		return fmt.Errorf("LiveKit API URL must use HTTP or HTTPS")
	}
	if c.APIKey == "" || len(c.APISecret) < 32 || strings.ContainsAny(c.APIKey, " \r\n\t") {
		return fmt.Errorf("LiveKit API credentials are required")
	}
	if c.Timeout <= 0 || c.TokenTTL <= 0 || c.TokenTTL > time.Hour || c.EmptyTimeout < time.Second {
		return fmt.Errorf("LiveKit timeouts and bounded token lifetime are required")
	}
	return nil
}

type LiveKitClient struct {
	config LiveKitConfig
	http   *http.Client
}

func NewLiveKitClient(cfg LiveKitConfig) (*LiveKitClient, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configure LiveKit: %w", err)
	}
	return &LiveKitClient{config: cfg, http: &http.Client{Timeout: cfg.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (c *LiveKitClient) token(subject string, grant map[string]any) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"iss": c.config.APIKey, "sub": subject, "nbf": now.Unix(), "iat": now.Unix(), "exp": now.Add(c.config.TokenTTL).Unix(), "video": grant}).SignedString([]byte(c.config.APISecret))
}

func (c *LiveKitClient) call(ctx context.Context, method string, payload any, grant map[string]any, output any) error {
	token, err := c.token("", grant)
	if err != nil {
		return fmt.Errorf("sign LiveKit request: %w", err)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode LiveKit request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.config.APIURL, "/")+"/twirp/livekit.RoomService/"+method, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("prepare LiveKit request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("LiveKit %s: %w", method, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound && method == "DeleteRoom" {
		return nil
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("LiveKit %s returned HTTP %d: %w", method, response.StatusCode, ErrProviderUnavailable)
	}
	if output == nil {
		_, err = io.Copy(io.Discard, io.LimitReader(response.Body, 65536))
		return err
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 65536)).Decode(output); err != nil {
		return fmt.Errorf("decode LiveKit %s: %w", method, err)
	}
	return nil
}

func (c *LiveKitClient) CreateRoom(ctx context.Context, room string) (string, error) {
	var result struct {
		Name string `json:"name"`
	}
	err := c.call(ctx, "CreateRoom", map[string]any{"name": room, "empty_timeout": int64(c.config.EmptyTimeout / time.Second)}, map[string]any{"roomCreate": true}, &result)
	if err != nil {
		return "", err
	}
	if result.Name != room {
		return "", fmt.Errorf("LiveKit returned an inconsistent room")
	}
	return c.config.PublicURL, nil
}

func (c *LiveKitClient) IssueToken(ctx context.Context, room string, actor uuid.UUID, role interview.ParticipantRole) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if room == "" || actor == uuid.Nil || !role.Valid() {
		return "", fmt.Errorf("valid room, participant and role are required")
	}
	return c.token(actor.String(), map[string]any{"room": room, "roomJoin": true, "canSubscribe": true, "canPublish": role != interview.RoleObserver, "canPublishData": role != interview.RoleObserver})
}

func (c *LiveKitClient) EndRoom(ctx context.Context, room string) error {
	return c.call(ctx, "DeleteRoom", map[string]any{"room": room}, map[string]any{"room": room, "roomCreate": true}, nil)
}
