package converter

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	datepb "google.golang.org/genproto/googleapis/type/date"
)

func TestToUpdatePreferencesInput(t *testing.T) {
	for _, tc := range []struct {
		name           string
		relocate       *bool
		minimum        *string
		maximum        *string
		wantRelocation preferences.Relocation
		valid          bool
	}{
		{
			name:           "zero and false",
			relocate:       func() *bool { b := false; return &b }(),
			minimum:        func() *string { s := "0"; return &s }(),
			maximum:        func() *string { s := "123.45"; return &s }(),
			wantRelocation: preferences.RelocationNotAllowed,
			valid:          true,
		},
		{
			name:           "absent",
			wantRelocation: preferences.RelocationUnspecified,
			valid:          true,
		},
		{
			name:    "invalid amount",
			minimum: func() *string { s := "1.234"; return &s }(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			currency := "USD"
			req := &pb.UpdatePreferencesRequest{
				CandidateId:            uuid.NewString(),
				ExpectedProfileVersion: 11,
				ExpectedVersion:        3,
				Details: &pb.CareerPreferenceDetailsInput{
					WillingToRelocate: tc.relocate,
					SeniorityLevels:   []pb.SeniorityLevel{pb.SeniorityLevel_SENIORITY_LEVEL_SENIOR},
					EmploymentTypes:   []pb.EmploymentType{pb.EmploymentType_EMPLOYMENT_TYPE_FULL_TIME},
					WorkFormats:       []pb.WorkFormat{pb.WorkFormat_WORK_FORMAT_REMOTE},
					Compensation: &pb.CompensationExpectationInput{
						Minimum:  tc.minimum,
						Maximum:  tc.maximum,
						Currency: &currency,
						Period:   pb.CompensationPeriod_COMPENSATION_PERIOD_MONTH,
					},
				},
			}
			in, err := ToUpdatePreferencesInput(uuid.New(), req)
			if !tc.valid {
				if !apperr.IsType(err, apperr.TypeInvalidArgument) {
					t.Fatalf("invalid amount accepted: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			d := in.Details
			if in.ExpectedProfileVersion != 11 || in.ExpectedVersion != 3 || d.Relocation != tc.wantRelocation || d.SeniorityLevels[0] != "SENIOR" || d.EmploymentTypes[0] != "FULL_TIME" || d.WorkFormats[0] != "REMOTE" {
				t.Fatal("versions or enum mapping lost")
			}
			if tc.minimum != nil && (!d.Compensation.Minimum.Specified || d.Compensation.Minimum.MinorUnits != 0 || d.Compensation.Maximum.MinorUnits != 12345) {
				t.Fatal("compensation precision lost")
			}
			if tc.relocate != nil {
				*tc.relocate = true
				if in.Details.Relocation != tc.wantRelocation {
					t.Fatal("input alias retained")
				}
			}
		})
	}
}

func TestPreferenceDetails(t *testing.T) {
	for _, tc := range []struct {
		name    string
		plan    preferences.CareerPlan
		present bool
	}{
		{name: "absent"},
		{
			name: "zero",
			plan: preferences.CareerPlan{
				Relocation: preferences.RelocationNotAllowed,
				Compensation: preferences.Compensation{
					Minimum: preferences.Amount{Specified: true},
					Maximum: preferences.Amount{
						MinorUnits: 12345,
						Specified:  true,
					},
					Currency: "USD",
					Period:   preferences.SalaryPerMonth,
				},
			},
			present: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := preferenceDetails(tc.plan)
			if !tc.present {
				if out.Compensation != nil || out.WillingToRelocate != nil {
					t.Fatal("absence became a zero value")
				}
				return
			}
			if out.Compensation.GetMinimum() != "0.00" || out.Compensation.GetMaximum() != "123.45" || out.WillingToRelocate == nil || out.GetWillingToRelocate() {
				t.Fatal("presence or amount changed")
			}
		})
	}
}

func TestAmount(t *testing.T) {
	for _, tc := range []struct {
		name  string
		raw   string
		valid bool
		want  int64
	}{
		{
			"zero",
			"0",
			true,
			0,
		},
		{
			"decimal",
			"123.45",
			true,
			12345,
		},
		{
			"negative",
			"-1",
			false,
			0,
		},
		{
			"precision",
			"1.234",
			false,
			0,
		},
		{
			"leading zero",
			"01",
			false,
			0,
		},
		{
			"overflow",
			"10000000000000000",
			false,
			0,
		},
		{
			"exponent",
			"1e3",
			false,
			0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := amount(&tc.raw)
			if !tc.valid {
				if !apperr.IsType(err, apperr.TypeInvalidArgument) {
					t.Fatalf("accepted %q: %v", tc.raw, err)
				}
				return
			}
			if err != nil || !got.Specified || got.MinorUnits != tc.want {
				t.Fatalf("amount=%+v, error=%v", got, err)
			}
		})
	}
}

func TestToAddExperienceInput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		date  *datepb.Date
		valid bool
	}{
		{
			"leap date",
			&datepb.Date{
				Year:  2024,
				Month: 2,
				Day:   29,
			},
			true,
		},
		{
			"invalid leap date",
			&datepb.Date{
				Year:  2025,
				Month: 2,
				Day:   29,
			},
			false,
		},
		{
			"partial date",
			&datepb.Date{Year: 2024},
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, candidate, request := uuid.New(), uuid.New(), uuid.New()
			in, err := ToAddExperienceInput(actor, &pb.AddExperienceRequest{
				CandidateId:            candidate.String(),
				CreateRequestId:        request.String(),
				ExpectedProfileVersion: 5,
				Details: &pb.ExperienceDetailsInput{
					CompanyName: "Company",
					Title:       "Engineer",
					StartedOn:   tc.date,
				},
			})
			if !tc.valid {
				if !apperr.IsType(err, apperr.TypeInvalidArgument) {
					t.Fatalf("invalid date accepted: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if in.ActorID != actor || in.CandidateID != candidate || in.RequestID != request || in.ExpectedProfileVersion != 5 || !in.Details.EndedOn.IsZero() || in.Details.StartedOn.Day() != 29 {
				t.Fatal("date or independent version mapping failed")
			}
		})
	}
}

func TestToGetCandidateProfileResponse(t *testing.T) {
	for _, tc := range []struct {
		name     string
		children int
	}{
		{
			"empty children",
			0,
		},
		{
			"multiple children",
			2,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			cid := uuid.New()
			d := view.Document{Card: view.Card{
				CandidateID:  cid,
				Details:      profile.Presentation{DisplayName: "Candidate"},
				SearchStatus: profile.OpenToWork,
			}}
			for i := 0; i < tc.children; i++ {
				d.Experiences = append(d.Experiences, view.Experience{
					ID:          uuid.New(),
					CandidateID: cid,
					Version:     7,
					CreatedAt:   now,
					UpdatedAt:   now,
					Details: experience.Employment{
						CompanyName: "Company",
						Title:       "Engineer",
						StartedOn:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					},
				})
				d.Educations = append(d.Educations, view.Education{
					ID:          uuid.New(),
					CandidateID: cid,
					Version:     7,
					CreatedAt:   now,
					UpdatedAt:   now,
					Details:     education.Studies{Institution: "University"},
				})
			}
			out := ToGetCandidateProfileResponse(d)
			if err := out.ValidateAll(); err != nil {
				t.Fatal(err)
			}
			if len(out.Profile.Experiences) != tc.children || len(out.Profile.Educations) != tc.children {
				t.Fatal("child collections lost")
			}
			for _, e := range out.Profile.Experiences {
				if e.Version != 7 || e.CandidateId != cid.String() {
					t.Fatal("projection metadata lost")
				}
			}
		})
	}
}

func TestEncodePageToken(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ordinal *int32
	}{
		{
			"absent",
			nil,
		},
		{
			"version",
			func() *int32 { n := int32(12); return &n }(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope := PageScope{
				ActorID:    uuid.New(),
				ResourceID: uuid.New(),
				Kind:       "versions",
			}
			token, err := encodePageToken(nil, tc.ordinal, scope)
			if err != nil {
				t.Fatal(err)
			}
			if tc.ordinal == nil {
				if token != "" {
					t.Fatal("empty cursor emitted token")
				}
				return
			}
			cursor, before, err := decodePageToken(token, scope)
			if err != nil || cursor != nil || before == nil || *before != 12 {
				t.Fatalf("version cursor: %v", err)
			}
		})
	}
}

func TestDecodePageToken(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  string
		bad   int
		valid bool
	}{
		{
			name:  "valid",
			valid: true,
		},
		{
			name: "foreign kind",
			kind: "resumes",
		},
		{
			name: "malformed",
			bad:  1,
		},
		{
			name: "trailing data",
			bad:  2,
		},
		{
			name: "unknown fields",
			bad:  3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope := PageScope{
				ActorID:    uuid.New(),
				ResourceID: uuid.New(),
				Kind:       "versions",
			}
			ordinal := int32(12)
			token, err := encodePageToken(nil, &ordinal, scope)
			if err != nil {
				t.Fatal(err)
			}
			if tc.kind != "" {
				scope.Kind = tc.kind
			}
			switch tc.bad {
			case 1:
				token = "!"
			case 2:
				raw, _ := base64.RawURLEncoding.DecodeString(token)
				token = base64.RawURLEncoding.EncodeToString(append(raw, []byte(`{}`)...))
			case 3:
				token = base64.RawURLEncoding.EncodeToString([]byte(`{"unexpected":true}`))
			}
			_, before, err := decodePageToken(token, scope)
			if tc.valid {
				if err != nil || before == nil || *before != 12 {
					t.Fatal("valid cursor lost")
				}
			} else if !apperr.IsType(err, apperr.TypeInvalidArgument) {
				t.Fatalf("invalid token accepted: %v", err)
			}
		})
	}
}
