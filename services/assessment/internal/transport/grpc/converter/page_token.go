package converter

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"slices"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type pageScope struct {
	Collection string           `json:"collection"`
	ResourceID uuid.UUID        `json:"resource_id"`
	Statuses   []session.Status `json:"statuses,omitempty"`
}

type pageToken struct {
	Version   int        `json:"version"`
	Scope     pageScope  `json:"scope"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	ID        *uuid.UUID `json:"id,omitempty"`
	Ordinal   uint32     `json:"ordinal,omitempty"`
}

func assignedScope(actor uuid.UUID, statuses []session.Status) pageScope {
	filter := slices.Clone(statuses)
	slices.Sort(filter)

	return pageScope{Collection: "assignments", ResourceID: actor, Statuses: filter}
}

func decodeToken(value string, scope pageScope) (pageToken, error) {
	var token pageToken
	raw, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil {
		return token, status.Error(codes.InvalidArgument, "invalid page token")
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&token); err != nil {
		return token, status.Error(codes.InvalidArgument, "invalid page token")
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return token, status.Error(codes.InvalidArgument, "invalid page token")
	}

	if token.Version != 1 || token.Scope.ResourceID != scope.ResourceID ||
		token.Scope.Collection != scope.Collection || !slices.Equal(token.Scope.Statuses, scope.Statuses) {
		return token, status.Error(codes.InvalidArgument, "page token does not match request")
	}

	return token, nil
}

func encodeToken(token pageToken) (string, error) {
	raw, err := json.Marshal(token)
	if err != nil {
		return "", status.Error(codes.Internal, "could not encode page token")
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func decodeCursor(value string, scope pageScope) (*readmodel.TimeCursor, error) {
	if value == "" {
		return nil, nil
	}

	token, err := decodeToken(value, scope)
	if err != nil {
		return nil, err
	}

	if token.CreatedAt == nil || token.CreatedAt.IsZero() || token.ID == nil || *token.ID == uuid.Nil || token.Ordinal != 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid page cursor")
	}

	return &readmodel.TimeCursor{CreatedAt: token.CreatedAt.UTC(), ID: *token.ID}, nil
}

func encodeCursor(cursor *readmodel.TimeCursor, scope pageScope) (string, error) {
	if cursor == nil {
		return "", nil
	}

	if cursor.CreatedAt.IsZero() || cursor.ID == uuid.Nil {
		return "", status.Error(codes.Internal, "invalid page cursor")
	}

	at := cursor.CreatedAt.UTC()
	return encodeToken(pageToken{Version: 1, Scope: scope, CreatedAt: &at, ID: &cursor.ID})
}

func decodeOrdinal(value string, templateID uuid.UUID) (uint32, error) {
	if value == "" {
		return 0, nil
	}

	token, err := decodeToken(value, pageScope{Collection: "revisions", ResourceID: templateID})
	if err != nil {
		return 0, err
	}

	if token.Ordinal == 0 || token.CreatedAt != nil || token.ID != nil {
		return 0, status.Error(codes.InvalidArgument, "invalid revision cursor")
	}

	return token.Ordinal, nil
}

func encodeOrdinal(ordinal uint32, templateID uuid.UUID) (string, error) {
	if ordinal == 0 {
		return "", nil
	}

	return encodeToken(pageToken{
		Version: 1,
		Scope:   pageScope{Collection: "revisions", ResourceID: templateID},
		Ordinal: ordinal,
	})
}
