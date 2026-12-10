package registration

import (
	"errors"
	"testing"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

func TestRequireComplete(t *testing.T) {
	for _, tc := range []struct {
		name    string
		details Details
		want    error
	}{
		{"complete", Details{LegalName: "Employer LLC", Country: "RU", Number: "123"}, nil},
		{"incomplete", Details{LegalName: "Employer LLC"}, domain.ErrInvalid},
		{
			"country shape",
			Details{LegalName: "Employer LLC", Country: "RUS", Number: "123"},
			domain.ErrInvalid,
		},
		{
			"blank registration number",
			Details{LegalName: "Employer LLC", Country: "RU", Number: " "},
			domain.ErrInvalid,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.details.RequireComplete(); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v,want=%v", err, tc.want)
			}
		})
	}
}
