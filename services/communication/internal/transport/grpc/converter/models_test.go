package converter

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

func TestConversationCursor(t *testing.T) {
	actor := uuid.New()
	cursor := &readmodel.ConversationCursor{UpdatedAt: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC), ID: uuid.New()}
	token, err := encodeConversationCursor(cursor, actor, true)
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name     string
		value    string
		actor    uuid.UUID
		archived bool
		want     codes.Code
	}{
		{"round trip", token, actor, true, codes.OK},
		{"another actor", token, uuid.New(), true, codes.InvalidArgument},
		{"changed filter", token, actor, false, codes.InvalidArgument},
		{"bad base64", "not!base64", actor, true, codes.InvalidArgument},
		{"empty", "", actor, true, codes.OK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeConversationCursor(tt.value, tt.actor, tt.archived)
			if status.Code(err) != tt.want {
				t.Fatal(err)
			}

			if tt.name == "round trip" && (got.ID != cursor.ID || !got.UpdatedAt.Equal(cursor.UpdatedAt)) {
				t.Fatal("cursor changed")
			}
		})
	}
}

func TestConversationCursorShape(t *testing.T) {
	actor, id := uuid.New(), uuid.New()
	valid := `{"version":1,"actor_id":"` + actor.String() + `","include_archived":false,"updated_at":"2026-12-12T10:00:00Z","id":"` + id.String() + `"}`
	for _, tt := range []struct {
		name string
		raw  string
	}{
		{"unknown field", strings.TrimSuffix(valid, "}") + `,"extra":true}`},
		{"trailing object", valid + `{}`},
		{"wrong version", strings.Replace(valid, `"version":1`, `"version":2`, 1)},
		{"zero cursor", strings.Replace(valid, id.String(), uuid.Nil.String(), 1)},
		{"missing time", strings.Replace(valid, `"updated_at":"2026-12-12T10:00:00Z",`, "", 1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeConversationCursor(base64.RawURLEncoding.EncodeToString([]byte(tt.raw)), actor, false)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("token shape: %v", err)
			}
		})
	}
}

func TestMessageTombstone(t *testing.T) {
	for _, name := range []string{"redact content and attachments without mutation"} {
		t.Run(name, func(t *testing.T) {
			now := time.Now()
			value := &message.Message{
				ID:             uuid.New(),
				ConversationID: uuid.New(),
				SenderID:       uuid.New(),
				Sequence:       1,
				Version:        2,
				Status:         message.SoftDeleted,
				Content:        "private original",
				Attachments:    []attachment.Attachment{{FileName: "private file"}},
				CreatedAt:      now,
				UpdatedAt:      now,
				DeletedAt:      now,
			}

			out, err := MessageView(readmodel.Message{Message: value, Reactions: []readmodel.ReactionSummary{{Code: "LIKE", Count: 2}}, ThreadReplyCount: 1})
			if err != nil {
				t.Fatal(err)
			}

			if out.Message.Content != "" || len(out.Message.Attachments) != 0 || len(out.Reactions) != 0 {
				t.Fatal("deleted content exposed")
			}

			if value.Content != "private original" || len(value.Attachments) != 1 {
				t.Fatal("conversion changed domain")
			}
		})
	}
}

func TestSendResultVisibility(t *testing.T) {
	now := time.Now()
	msg := &message.Message{
		ID:             uuid.New(),
		ConversationID: uuid.New(),
		SenderID:       uuid.New(),
		Sequence:       1,
		Version:        1,
		Status:         message.Sent,
		CreatedAt:      now,
		UpdatedAt:      now,
		Content:        "text",
	}

	for _, tt := range []struct {
		name    string
		state   sendoperation.Status
		visible bool
		wrong   bool
		want    codes.Code
	}{
		{"preparing", sendoperation.Preparing, false, false, codes.OK},
		{"ready", sendoperation.Ready, false, false, codes.OK},
		{"failed", sendoperation.Failed, false, false, codes.OK},
		{"sent", sendoperation.Sent, true, false, codes.OK},
		{"uncommitted visible", sendoperation.Ready, true, false, codes.Internal},
		{"sent missing message", sendoperation.Sent, false, false, codes.Internal},
		{"sent foreign result", sendoperation.Sent, true, true, codes.Internal},
	} {
		t.Run(tt.name, func(t *testing.T) {
			op := &sendoperation.Operation{
				ID:             uuid.New(),
				ConversationID: msg.ConversationID,
				MessageID:      msg.ID,
				Status:         tt.state,
				Version:        1,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			if tt.state == sendoperation.Sent {
				op.MessageSequence = 1
			}

			if tt.wrong {
				op.MessageID = uuid.New()
			}

			var view readmodel.Message
			if tt.visible {
				view.Message = msg
			}
			_, err := FromSendMessageOutput(op, view, 1)
			if status.Code(err) != tt.want {
				t.Fatal(err)
			}
		})
	}
}

func TestIdentifierConversions(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value string
		want  codes.Code
	}{
		{"valid", uuid.NewString(), codes.OK},
		{"zero", uuid.Nil.String(), codes.InvalidArgument},
		{"malformed", "invalid", codes.InvalidArgument},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ToGetMessageInput(&pb.GetMessageRequest{ConversationId: tt.value, MessageId: uuid.NewString()})
			if status.Code(err) != tt.want {
				t.Fatal(err)
			}
		})
	}
}
