package requesthash

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

type Hasher struct{}

func (Hasher) Hash(attributes ...any) (string, error) {
	raw, err := json.Marshal(attributes)
	if err != nil {
		return "", fmt.Errorf("encode communication request attributes: %w", err)
	}

	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func (h Hasher) HashSend(actorID, conversationID uuid.UUID, content string, files []uuid.UUID, replyID uuid.UUID) (string, error) {
	canonical := append([]uuid.UUID{}, files...)
	slices.SortFunc(canonical, func(a, b uuid.UUID) int {
		return bytes.Compare(a[:], b[:])
	})
	return h.Hash(actorID, conversationID, content, canonical, replyID)
}
