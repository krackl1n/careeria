package events

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
)

func field(payload map[string]any, path string) (any, error) {
	var value any = payload
	for _, key := range strings.Split(path, ".") {
		object, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("event field not found")
		}
		value, ok = object[key]
		if !ok {
			return nil, fmt.Errorf("event field not found")
		}
	}
	return value, nil
}

func decode(raw []byte, route Route, max int) ([]uuid.UUID, content.Parameters, error) {
	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil {
		return nil, nil, fmt.Errorf("invalid event payload")
	}
	value, err := field(payload, route.RecipientField)
	if err != nil {
		return nil, nil, err
	}
	var values []any
	switch v := value.(type) {
	case string:
		values = []any{v}
	case []any:
		values = v
	default:
		return nil, nil, fmt.Errorf("invalid recipients")
	}
	if len(values) == 0 || len(values) > max {
		return nil, nil, fmt.Errorf("recipient count exceeds bound")
	}
	recipients := make([]uuid.UUID, 0, len(values))
	seen := map[uuid.UUID]bool{}
	for _, value := range values {
		raw, ok := value.(string)
		if !ok {
			return nil, nil, fmt.Errorf("invalid recipient")
		}
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil {
			return nil, nil, fmt.Errorf("invalid recipient")
		}
		if !seen[id] {
			seen[id] = true
			recipients = append(recipients, id)
		}
	}
	parameters := content.Parameters{}
	for key, path := range route.Parameters {
		value, err := field(payload, path)
		if err != nil {
			return nil, nil, err
		}
		text, ok := value.(string)
		if !ok || len(text) > 8192 {
			return nil, nil, fmt.Errorf("invalid template parameter")
		}
		parameters[key] = text
	}
	return recipients, parameters, nil
}
