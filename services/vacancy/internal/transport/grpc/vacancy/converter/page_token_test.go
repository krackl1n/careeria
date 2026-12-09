package converter

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/vacancy/internal/domain/readmodel"
	querycase "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancyquery"
)

func TestEncodePageToken(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cursor *readmodel.Cursor
	}{
		{
			"absent",
			nil,
		},
		{
			"cursor",
			&readmodel.Cursor{
				ID:   uuid.New(),
				Time: time.Now().UTC().Truncate(time.Microsecond),
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			company := uuid.New()
			token, err := encodePageToken(tc.cursor, company, querycase.ViewPublic)
			if err != nil {
				t.Fatal(err)
			}
			if tc.cursor == nil {
				if token != "" {
					t.Fatal("absent cursor emitted token")
				}
				return
			}
			got, err := decodePageToken(token, company, querycase.ViewPublic)
			if err != nil || got.ID != tc.cursor.ID || !got.Time.Equal(tc.cursor.Time) {
				t.Fatalf("round trip: %+v, %v", got, err)
			}
		})
	}
}

func TestDecodePageToken(t *testing.T) {
	for _, tc := range []struct {
		name           string
		malformed      bool
		foreignCompany bool
		foreignView    bool
		valid          bool
	}{
		{
			name:  "valid",
			valid: true,
		},
		{
			name:      "malformed",
			malformed: true,
		},
		{
			name:           "foreign company",
			foreignCompany: true,
		},
		{
			name:        "foreign view",
			foreignView: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			company := uuid.New()
			cursor := &readmodel.Cursor{
				ID:   uuid.New(),
				Time: time.Now().UTC(),
			}
			token, err := encodePageToken(cursor, company, querycase.ViewPublic)
			if err != nil {
				t.Fatal(err)
			}
			view := querycase.ViewPublic
			if tc.malformed {
				token = "invalid!"
			}
			if tc.foreignCompany {
				company = uuid.New()
			}
			if tc.foreignView {
				view = querycase.ViewCompany
			}
			got, err := decodePageToken(token, company, view)
			if tc.valid {
				if err != nil || got.ID != cursor.ID {
					t.Fatalf("cursor lost: %v", err)
				}
			} else if !apperr.IsType(err, apperr.TypeInvalidArgument) {
				t.Fatalf("invalid scope accepted: %v", err)
			}
		})
	}
}
