package converter

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

type pageToken struct {
	Version   int `json:"version"`
	Actor     uuid.UUID
	Resource  uuid.UUID
	Kind      string
	CreatedAt time.Time `json:"at,omitempty"`
	ID        uuid.UUID `json:"id,omitempty"`
	Ordinal   int32     `json:"ordinal,omitempty"`
}

func decodePageToken(raw string, scope PageScope) (*view.Cursor, *int32, error) {
	if raw == "" {
		return nil, nil, nil
	}

	if len(raw) > 4096 {
		return nil, nil, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, nil, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var t pageToken
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&t) != nil {
		return nil, nil, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	if d.Decode(&struct{}{}) != io.EOF || t.Version != 1 || t.Actor != scope.ActorID || t.Resource != scope.ResourceID || t.Kind != scope.Kind {
		return nil, nil, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	if scope.Kind == "versions" {
		if t.Ordinal < 1 || !t.CreatedAt.IsZero() || t.ID != uuid.Nil {
			return nil, nil, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
		}

		return nil, &t.Ordinal, nil
	}

	if t.CreatedAt.IsZero() || t.CreatedAt.Year() < 1 || t.CreatedAt.Year() > 9999 || t.ID == uuid.Nil || t.Ordinal != 0 {
		return nil, nil, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	return &view.Cursor{
		CreatedAt: t.CreatedAt,
		ID:        t.ID,
	}, nil, nil
}

func encodePageToken(cursor *view.Cursor, ordinal *int32, scope PageScope) (string, error) {
	if cursor == nil && ordinal == nil {
		return "", nil
	}

	t := pageToken{
		Version:  1,
		Actor:    scope.ActorID,
		Resource: scope.ResourceID,
		Kind:     scope.Kind,
	}
	if scope.Kind == "versions" {
		if ordinal == nil || *ordinal < 1 || cursor != nil {
			return "", fmt.Errorf("service returned invalid version cursor")
		}

		t.Ordinal = *ordinal
	} else {
		if cursor == nil || cursor.ID == uuid.Nil || cursor.CreatedAt.IsZero() || ordinal != nil {
			return "", fmt.Errorf("service returned invalid cursor")
		}

		t.CreatedAt = cursor.CreatedAt
		t.ID = cursor.ID
	}

	data, err := json.Marshal(t)
	if err != nil {
		return "", apperr.Wrap("converter.encodePageToken", err)
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}
