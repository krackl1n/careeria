package readreceipt

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
)

func TestAdvance(t *testing.T) {
	for _, tt := range []struct {
		name         string
		sequence     int64
		visible      int64
		foreign      bool
		wantSequence int64
		want         error
	}{
		{"forward", 7, 1, false, 7, nil},
		{"same", 5, 1, false, 5, nil},
		{"backwards", 3, 1, false, 5, nil},
		{"before join", 3, 4, false, 5, domain.ErrBeforeMembership},
		{"cross conversation", 7, 1, true, 5, domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			r, err := New(uuid.New(), uuid.New(), now)
			if err != nil {
				t.Fatal(err)
			}

			r.LastReadSequence = 5
			conv := r.ConversationID
			if tt.foreign {
				conv = uuid.New()
			}

			changed, err := r.Advance(message.Reference{ID: uuid.New(), ConversationID: conv, Sequence: tt.sequence}, tt.visible, now)
			if !errors.Is(err, tt.want) || r.LastReadSequence != tt.wantSequence || changed != (tt.wantSequence > 5) {
				t.Fatalf("advance %t to %d: %v", changed, r.LastReadSequence, err)
			}
		})
	}
}
