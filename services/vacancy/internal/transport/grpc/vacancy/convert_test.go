package vacancy

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

type commandStub struct {
	CommandService
	fields []domain.DescriptionField
	values domain.JobDescription
}

func (s *commandStub) UpdateDetails(_ context.Context, id uuid.UUID, _ int64, fields []domain.DescriptionField, values domain.JobDescription) (*domain.Vacancy, error) {
	s.fields = fields
	s.values = values
	return domain.NewDraft(id, uuid.New(), uuid.New(), domain.JobDescription{
		Title:      "Engineer",
		WorkFormat: domain.WorkRemote,
	}, time.Now())
}

func TestUpdateVacancyDetails(t *testing.T) {
	for _, tc := range []struct {
		name     string
		location *string
	}{
		{name: "clear location"},
		{
			name:     "set location",
			location: func() *string { s := "Moscow"; return &s }(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commands := &commandStub{}
			handler, err := NewHandler(commands)
			if err != nil {
				t.Fatal(err)
			}
			ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-principal-sub", uuid.NewString()))
			zero := "0.00"
			_, err = handler.UpdateVacancyDetails(ctx, &pb.UpdateVacancyDetailsRequest{
				VacancyId:       uuid.NewString(),
				ExpectedVersion: 1,
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{
					"location",
					"compensation",
					"skills",
				}},
				Location:     tc.location,
				Compensation: &pb.CompensationInput{Minimum: &zero},
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(commands.fields) != 3 || commands.fields[0] != domain.LocationField || commands.fields[2] != domain.SkillsField || commands.values.Compensation == nil || *commands.values.Compensation.Minimum != 0 {
				t.Fatal("mask or zero amount lost")
			}
			if (commands.values.Location == nil) != (tc.location == nil) {
				t.Fatal("location presence lost")
			}
			if tc.location != nil && *commands.values.Location != *tc.location {
				t.Fatal("location lost")
			}
		})
	}
}
