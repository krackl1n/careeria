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

func TestPreferencesPreservePresenceAndExactAmount(t *testing.T) {
	zero, max, currency := "0", "123.45", "USD"
	relocate := false
	req := &pb.UpdatePreferencesRequest{
		CandidateId:            uuid.NewString(),
		ExpectedProfileVersion: 11,
		ExpectedVersion:        3,
		Details: &pb.CareerPreferenceDetailsInput{
			WillingToRelocate: &relocate,
			SeniorityLevels:   []pb.SeniorityLevel{pb.SeniorityLevel_SENIORITY_LEVEL_SENIOR},
			EmploymentTypes:   []pb.EmploymentType{pb.EmploymentType_EMPLOYMENT_TYPE_FULL_TIME},
			WorkFormats:       []pb.WorkFormat{pb.WorkFormat_WORK_FORMAT_REMOTE},
			Compensation: &pb.CompensationExpectationInput{
				Minimum:  &zero,
				Maximum:  &max,
				Currency: &currency,
				Period:   pb.CompensationPeriod_COMPENSATION_PERIOD_MONTH,
			},
		},
	}
	input, err := ToUpdatePreferencesInput(uuid.New(), req)
	if err != nil {
		t.Fatal(err)
	}

	d := input.Details
	if input.ExpectedProfileVersion != 11 || input.ExpectedVersion != 3 || !d.Compensation.Minimum.Specified || d.Compensation.Minimum.MinorUnits != 0 || d.Compensation.Maximum.MinorUnits != 12345 || d.Compensation.Period != "MONTH" || d.Relocation != preferences.RelocationNotAllowed {
		t.Fatal("optional values or amounts changed")
	}

	req.Details.WillingToRelocate = nil
	relocate = true
	if input.Details.Relocation == preferences.RelocationAllowed {
		t.Fatal("input alias retained")
	}

	output := preferenceDetails(d)
	if output.Compensation.GetMinimum() != "0.00" || output.Compensation.GetMaximum() != "123.45" || output.WillingToRelocate == nil || output.GetWillingToRelocate() {
		t.Fatal("response presence changed")
	}

	if d.SeniorityLevels[0] != "SENIOR" || d.EmploymentTypes[0] != "FULL_TIME" || d.WorkFormats[0] != "REMOTE" {
		t.Fatal("enum conversion changed semantics")
	}

	for _, raw := range []string{
		"-1",
		"1.234",
		"01",
		"10000000000000000",
		"1e3",
	} {
		if _, err := amount(&raw); !apperr.IsType(err, apperr.TypeInvalidArgument) {
			t.Fatalf("accepted amount %q", raw)
		}
	}

	noAmount := preferenceDetails(preferences.CareerPlan{})
	if noAmount.Compensation != nil || noAmount.WillingToRelocate != nil {
		t.Fatal("absence became a zero value")
	}
}

func TestCalendarDatesAndIndependentVersions(t *testing.T) {
	actor, candidate, request := uuid.New(), uuid.New(), uuid.New()
	req := &pb.AddExperienceRequest{
		CandidateId:            candidate.String(),
		CreateRequestId:        request.String(),
		ExpectedProfileVersion: 5,
		Details: &pb.ExperienceDetailsInput{
			CompanyName: "Company",
			Title:       "Engineer",
			StartedOn: &datepb.Date{
				Year:  2024,
				Month: 2,
				Day:   29,
			},
		},
	}
	in, err := ToAddExperienceInput(actor, req)
	if err != nil {
		t.Fatal(err)
	}

	if in.ActorID != actor || in.CandidateID != candidate || in.RequestID != request || in.ExpectedProfileVersion != 5 || !in.Details.EndedOn.IsZero() || in.Details.StartedOn.Day() != 29 {
		t.Fatal("date or request mapping failed")
	}

	req.Details.StartedOn.Year = 2025
	if _, err := ToAddExperienceInput(actor, req); !apperr.IsType(err, apperr.TypeInvalidArgument) {
		t.Fatal("invalid leap date accepted")
	}

	req.Details.StartedOn = &datepb.Date{Year: 2024}
	if _, err := ToAddExperienceInput(actor, req); !apperr.IsType(err, apperr.TypeInvalidArgument) {
		t.Fatal("unsupported partial date accepted")
	}
}

func TestDocumentProjectionProducesValidContract(t *testing.T) {
	now := time.Now()
	cid := uuid.New()

	d := view.Document{
		Card: view.Card{
			CandidateID:  cid,
			Details:      profile.Presentation{DisplayName: "Candidate"},
			SearchStatus: profile.OpenToWork,
		},
		Experiences: []view.Experience{{
			ID:          uuid.New(),
			CandidateID: cid,
			Version:     7,
			CreatedAt:   now,
			UpdatedAt:   now,
			Details: experience.Employment{
				CompanyName: "Company",
				Title:       "Engineer",
				StartedOn:   time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
			},
		}},
		Educations: []view.Education{{
			ID:          uuid.New(),
			CandidateID: cid,
			Version:     7,
			CreatedAt:   now,
			UpdatedAt:   now,
			Details:     education.Studies{Institution: "University"},
		}},
	}
	out := ToGetCandidateProfileResponse(d)
	if err := out.ValidateAll(); err != nil {
		t.Fatal(err)
	}

	if out.Profile.Experiences[0].Version != 7 || out.Profile.Experiences[0].CandidateId != cid.String() {
		t.Fatal("projection metadata lost")
	}
}

func TestPageTokenRejectsMalformedAndForeignScopes(t *testing.T) {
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

	cursor, before, err := decodePageToken(token, scope)
	if err != nil || cursor != nil || before == nil || *before != 12 {
		t.Fatalf("version cursor: %v", err)
	}

	foreign := scope
	foreign.Kind = "resumes"
	if _, _, err := decodePageToken(token, foreign); !apperr.IsType(err, apperr.TypeInvalidArgument) {
		t.Fatal("foreign query token accepted")
	}

	raw, _ := base64.RawURLEncoding.DecodeString(token)
	for _, bad := range []string{"!", base64.RawURLEncoding.EncodeToString(append(raw, []byte(`{}`)...)), base64.RawURLEncoding.EncodeToString([]byte(`{"unexpected":true}`))} {
		if _, _, err := decodePageToken(bad, scope); !apperr.IsType(err, apperr.TypeInvalidArgument) {
			t.Fatal("malformed token accepted")
		}
	}
}
