package events

import (
	"encoding/json"
	"fmt"
)

type Encoder struct{}

func (Encoder) Encode(payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode communication event: %w", err)
	}

	return raw, nil
}
