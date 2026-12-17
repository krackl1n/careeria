package livekit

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

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

type Config struct {
	APIURL       string
	PublicURL    string
	APIKey       string
	APISecret    string
	Timeout      time.Duration
	TokenTTL     time.Duration
	EmptyTimeout time.Duration
}

func (c Config) Validate() error {
	for _, raw := range []string{c.APIURL, c.PublicURL} {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("invalid LiveKit endpoint")
		}
		if raw == c.APIURL && u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("LiveKit API URL must use HTTP or HTTPS")
		}
		if raw == c.PublicURL && u.Scheme != "ws" && u.Scheme != "wss" {
			return fmt.Errorf("LiveKit public URL must use WS or WSS")
		}
	}
	if c.APIKey == "" || strings.ContainsAny(c.APIKey, " \r\n\t") || len(c.APISecret) < 32 {
		return fmt.Errorf("LiveKit credentials are required")
	}
	if c.Timeout <= 0 || c.EmptyTimeout < time.Second || c.TokenTTL < time.Second || c.TokenTTL > time.Hour {
		return fmt.Errorf("invalid LiveKit timeout or token lifetime")
	}
	return nil
}

type Client struct {
	config Config
	http   *http.Client
}

func New(cfg Config) *Client {
	return &Client{config: cfg, http: &http.Client{Timeout: cfg.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) token(subject string, expires time.Time, video map[string]any) (string, error) {
	now := time.Now().Unix()
	if expires.Unix() <= now {
		return "", fmt.Errorf("LiveKit access already expired")
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss": c.config.APIKey, "sub": subject, "iat": now, "nbf": now, "exp": expires.Unix(), "video": video,
	}).SignedString([]byte(c.config.APISecret))
}

func (c *Client) createRoom(ctx context.Context, room string) error {
	token, err := c.token("", time.Now().Add(c.config.TokenTTL), map[string]any{"roomCreate": true})
	if err != nil {
		return fmt.Errorf("sign LiveKit request: %w", err)
	}
	body, err := json.Marshal(map[string]any{"name": room, "empty_timeout": int64(c.config.EmptyTimeout / time.Second)})
	if err != nil {
		return fmt.Errorf("encode LiveKit room: %w", err)
	}
	endpoint := strings.TrimRight(c.config.APIURL, "/") + "/twirp/livekit.RoomService/CreateRoom"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create LiveKit request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("provision LiveKit room: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("create LiveKit room: HTTP %d", response.StatusCode)
	}
	var result struct{ Name string }
	if err := json.NewDecoder(io.LimitReader(response.Body, 65536)).Decode(&result); err != nil {
		return fmt.Errorf("read LiveKit room: %w", err)
	}
	if result.Name != room {
		return fmt.Errorf("LiveKit room mismatch")
	}
	return nil
}

func (c *Client) IssueAccess(ctx context.Context, sessionID, actor uuid.UUID, expires time.Time) (readmodel.LiveCodingAccess, error) {
	room := "assessment-" + sessionID.String()
	if err := c.createRoom(ctx, room); err != nil {
		return readmodel.LiveCodingAccess{}, err
	}
	token, err := c.token(actor.String(), expires, map[string]any{"room": room, "roomJoin": true, "canSubscribe": true, "canPublish": true, "canPublishData": false})
	if err != nil {
		return readmodel.LiveCodingAccess{}, fmt.Errorf("sign LiveKit access: %w", err)
	}
	return readmodel.LiveCodingAccess{ServerURL: c.config.PublicURL, RoomName: room, ParticipantToken: token, ExpiresAt: time.Unix(expires.Unix(), 0).UTC()}, nil
}
