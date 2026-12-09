package converter

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/vacancy/internal/domain/readmodel"
	querycase "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancyquery"
)

type pageToken struct {
	CompanyID uuid.UUID      `json:"company_id"`
	View      querycase.View `json:"view"`
	Time      time.Time      `json:"time"`
	ID        uuid.UUID      `json:"id"`
}

func decodePageToken(value string, companyID uuid.UUID, mode querycase.View) (*readmodel.Cursor, error) {
	if value == "" {
		return nil, nil
	}

	if len(value) > 2048 {
		return nil, apperr.New(apperr.TypeInvalidArgument, "vacancy_rpc_invalid_input", "invalid page token", nil)
	}

	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, apperr.New(apperr.TypeInvalidArgument, "vacancy_rpc_invalid_input", "invalid page token", nil)
	}

	var token pageToken
	if err := json.Unmarshal(raw, &token); err != nil || token.CompanyID != companyID ||
		token.View != mode || token.Time.IsZero() || token.ID == uuid.Nil {
		return nil, apperr.New(apperr.TypeInvalidArgument, "vacancy_rpc_invalid_input", "invalid page token", nil)
	}

	return &readmodel.Cursor{
		Time: token.Time,
		ID:   token.ID,
	}, nil
}

func encodePageToken(cursor *readmodel.Cursor, companyID uuid.UUID, mode querycase.View) (string, error) {
	if cursor == nil {
		return "", nil
	}

	raw, err := json.Marshal(pageToken{
		CompanyID: companyID,
		View:      mode,
		Time:      cursor.Time,
		ID:        cursor.ID,
	})
	if err != nil {
		return "", apperr.Wrap("converter.encodePageToken", err)
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}
