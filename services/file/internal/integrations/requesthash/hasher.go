package requesthash

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type Hasher struct{}

func (Hasher) Hash(attributes ...any) (string, error) {
	raw, err := json.Marshal(attributes)
	if err != nil {
		return "", fmt.Errorf("encode company request attributes: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
