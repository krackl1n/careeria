package authorization

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
)

func TestAuthorize(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*access.Caller, *access.Resource)
		cancel bool
		want   error
	}{
		{name: "registered service resource"},
		{name: "unknown service", change: func(c *access.Caller, _ *access.Resource) { c.Service = "hiring" }, want: domain.ErrForbidden},
		{name: "another principal", change: func(c *access.Caller, _ *access.Resource) { c.IdentityID = uuid.New() }, want: domain.ErrForbidden},
		{name: "another resource owner", change: func(_ *access.Caller, r *access.Resource) { r.OwnerService = "hiring" }, want: domain.ErrForbidden},
		{name: "unknown purpose", change: func(_ *access.Caller, r *access.Resource) { r.Purpose = "other" }, want: domain.ErrForbidden},
		{
			name:   "unknown resource type",
			change: func(_ *access.Caller, r *access.Resource) { r.ResourceType = "application" },
			want:   domain.ErrForbidden,
		},
		{
			name:   "missing owner identity",
			change: func(_ *access.Caller, r *access.Resource) { r.OwnerIdentityID = uuid.Nil },
			want:   domain.ErrForbidden,
		},
		{name: "canceled", cancel: true, want: context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := access.Caller{Service: "candidate", IdentityID: uuid.New()}
			resource := access.Resource{
				OwnerService:    "candidate",
				OwnerIdentityID: uuid.New(),
				ResourceID:      uuid.New(),
				ResourceType:    "resume_version",
				Purpose:         "candidate_resume",
			}
			authorizer, err := New(
				Policy{Services: map[string]Rule{"candidate": {Purposes: []string{"candidate_resume"}, ResourceTypes: []string{"resume_version"}, Actions: []access.Action{access.BeginUpload}}}},
				map[string]uuid.UUID{"candidate": caller.IdentityID},
			)
			if err != nil {
				t.Fatal(err)
			}
			if tc.change != nil {
				tc.change(&caller, &resource)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.cancel {
				cancel()
			}
			err = authorizer.Authorize(ctx, caller, resource, access.BeginUpload)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v", err)
			}
			if tc.want == nil {
				if err := authorizer.Authorize(ctx, caller, resource, access.DownloadFile); !errors.Is(err, domain.ErrForbidden) {
					t.Fatal("action permission was ignored")
				}
			}
		})
	}
}
