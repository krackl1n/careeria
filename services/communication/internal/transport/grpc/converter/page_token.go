package converter

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

type conversationPageToken struct {
	Version         int       `json:"version"`
	ActorID         uuid.UUID `json:"actor_id"`
	IncludeArchived bool      `json:"include_archived"`
	UpdatedAt       time.Time `json:"updated_at"`
	ID              uuid.UUID `json:"id"`
}

func decodeConversationCursor(value string, actorID uuid.UUID, includeArchived bool) (*readmodel.ConversationCursor, error) {
	if value == "" {
		return nil, nil
	}

	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid conversation page token")
	}

	var token conversationPageToken
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&token); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid conversation page token")
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, status.Error(codes.InvalidArgument, "invalid conversation page token")
	}

	if token.Version != 1 || token.ActorID != actorID || token.IncludeArchived != includeArchived || token.UpdatedAt.IsZero() || token.ID == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "conversation page token does not match request")
	}

	return &readmodel.ConversationCursor{UpdatedAt: token.UpdatedAt.UTC(), ID: token.ID}, nil
}

func encodeConversationCursor(cursor *readmodel.ConversationCursor, actorID uuid.UUID, includeArchived bool) (string, error) {
	if cursor == nil {
		return "", nil
	}

	if cursor.UpdatedAt.IsZero() || cursor.ID == uuid.Nil || actorID == uuid.Nil {
		return "", status.Error(codes.Internal, "invalid conversation page cursor")
	}

	raw, err := json.Marshal(conversationPageToken{
		Version:         1,
		ActorID:         actorID,
		IncludeArchived: includeArchived,
		UpdatedAt:       cursor.UpdatedAt.UTC(),
		ID:              cursor.ID,
	})
	if err != nil {
		return "", status.Error(codes.Internal, "could not encode conversation page cursor")
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}
