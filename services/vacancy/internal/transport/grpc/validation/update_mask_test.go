package validation

import (
	"testing"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func TestUpdateMask(t *testing.T) {
	for _, test := range []struct {
		name  string
		paths []string
		valid bool
	}{
		{"empty", nil, false},
		{"missing title", []string{"title"}, false},
		{"unknown field", []string{"unknown"}, false},
		{"nested field", []string{"compensation.minimum"}, false},
		{"duplicate", []string{"location", "location"}, false},
		{"clear optional fields", []string{"location", "compensation", "skills"}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := UpdateMask(&pb.UpdateVacancyDetailsRequest{UpdateMask: &fieldmaskpb.FieldMask{Paths: test.paths}})
			if test.valid && err != nil {
				t.Fatal(err)
			}

			if !test.valid && status.Code(err) != codes.InvalidArgument {
				t.Fatalf("invalid mask accepted: %v", err)
			}
		})
	}
}
