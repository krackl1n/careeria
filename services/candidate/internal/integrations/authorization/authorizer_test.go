package authorization

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/authz"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type accessRecorder struct{ object authz.Object }

func (r *accessRecorder) Check(_ context.Context, a authz.Access) (authz.Decision, error) {
	r.object = a.Resource
	return authz.Decision{Allowed: true}, nil
}

func TestAuthorizerCheck(t *testing.T) {
	candidate, version := uuid.New(), uuid.New()
	for _, tc := range []struct {
		name       string
		permission profile.Permission
		version    uuid.UUID
		want       authz.Object
	}{
		{"view profile", profile.ViewProfile, uuid.Nil, authz.Resource("candidate", candidate.String())},
		{"search profiles", profile.Search, uuid.Nil, authz.Resource("platform", "careeria")},
		{"download selected version", profile.DownloadResume, version, authz.Resource("resume_version", version.String())},
		{"deny missing version", profile.DownloadResume, uuid.Nil, authz.Object{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := new(accessRecorder)
			a := Authorizer{Client: recorder}
			allowed, err := a.Check(context.Background(), uuid.New(), candidate, tc.version, tc.permission)
			if err != nil || allowed != (tc.want.ID != "") || recorder.object != tc.want {
				t.Fatalf("allowed=%v resource=%v err=%v", allowed, recorder.object, err)
			}
		})
	}
}
