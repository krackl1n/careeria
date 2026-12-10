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

	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
)

type pageScope struct {
	CompanyID  uuid.UUID `json:"company_id"`
	Collection string    `json:"collection"`
	Statuses   []string  `json:"statuses"`
}

type pageToken struct {
	Version int        `json:"version"`
	Scope   pageScope  `json:"scope"`
	Time    *time.Time `json:"time,omitempty"`
	ID      *uuid.UUID `json:"id,omitempty"`
	Ordinal int64      `json:"ordinal,omitempty"`
}

func newPageScope[T ~string](companyID uuid.UUID, collection string, statuses []T) pageScope {
	values := make([]string, len(statuses))
	for i, value := range statuses {
		values[i] = string(value)
	}
	slices.Sort(values)
	return pageScope{CompanyID: companyID, Collection: collection, Statuses: values}
}

func decodeToken(value string, scope pageScope) (pageToken, error) {
	var token pageToken
	raw, err := base64.RawURLEncoding.DecodeString(value)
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

	if token.Version != 1 || token.Scope.CompanyID != scope.CompanyID || token.Scope.Collection != scope.Collection || !slices.Equal(token.Scope.Statuses, scope.Statuses) {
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

func decodeCursor(value string, scope pageScope) (*readmodel.Cursor, error) {
	if value == "" {
		return nil, nil
	}
	token, err := decodeToken(value, scope)
	if err != nil {
		return nil, err
	}

	if token.Time == nil || token.Time.IsZero() || token.ID == nil || *token.ID == uuid.Nil || token.Ordinal != 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid page cursor")
	}

	return &readmodel.Cursor{Time: token.Time.UTC(), ID: *token.ID}, nil
}

func encodeCursor(cursor *readmodel.Cursor, scope pageScope) (string, error) {
	if cursor == nil {
		return "", nil
	}

	if cursor.Time.IsZero() || cursor.ID == uuid.Nil {
		return "", status.Error(codes.Internal, "invalid page cursor")
	}
	at := cursor.Time.UTC()
	id := cursor.ID
	return encodeToken(pageToken{Version: 1, Scope: scope, Time: &at, ID: &id})
}

func decodeOrdinal(value string, scope pageScope) (int64, error) {
	if value == "" {
		return 0, nil
	}
	token, err := decodeToken(value, scope)
	if err != nil {
		return 0, err
	}

	if token.Ordinal < 1 || token.Time != nil || token.ID != nil {
		return 0, status.Error(codes.InvalidArgument, "invalid verification page cursor")
	}

	return token.Ordinal, nil
}

func encodeOrdinal(ordinal int64, scope pageScope) (string, error) {
	if ordinal == 0 {
		return "", nil
	}

	if ordinal < 0 {
		return "", status.Error(codes.Internal, "invalid verification page cursor")
	}

	return encodeToken(pageToken{Version: 1, Scope: scope, Ordinal: ordinal})
}
