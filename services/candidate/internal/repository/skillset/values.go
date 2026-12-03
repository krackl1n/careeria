package skillset

import (
	"encoding/json"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func values(s domain.State) ([]any, error) {
	collection, err := json.Marshal(s.Skills)
	if err != nil {
		return nil, err
	}
	if string(collection) == "null" {
		collection = []byte("[]")
	}
	return []any{s.CandidateID, s.Version, s.CreatedAt, s.UpdatedAt, collection}, nil
}
