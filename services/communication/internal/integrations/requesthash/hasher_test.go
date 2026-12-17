package requesthash

import (
	"github.com/google/uuid"
	"testing"
)

func TestHashSend(t *testing.T) {
	actor, conversationID, first, second := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, tt := range []struct {
		name string
		a    []uuid.UUID
		b    []uuid.UUID
	}{
		{"empty presence", nil, []uuid.UUID{}},
		{"canonical file set", []uuid.UUID{first, second}, []uuid.UUID{second, first}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := Hasher{}
			firstHash, err := h.HashSend(actor, conversationID, "text", tt.a, uuid.Nil)
			if err != nil {
				t.Fatal(err)
			}

			secondHash, err := h.HashSend(actor, conversationID, "text", tt.b, uuid.Nil)
			if err != nil {
				t.Fatal(err)
			}

			if firstHash != secondHash {
				t.Fatal("equivalent file set changed hash")
			}
		})
	}
}
