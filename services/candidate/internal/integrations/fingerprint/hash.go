package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func Hash(input any) (string, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(raw)
	return hex.EncodeToString(hash[:]), nil
}
