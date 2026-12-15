package apperr

import (
	"context"
	"errors"
	"fmt"
	"testing"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestIdentityDirectory(t *testing.T) {
	for _, test := range []struct {
		name   string
		source error
		kind   Kind
		code   string
	}{
		{name: "success"},
		{name: "unknown or inactive", source: domain.ErrNotFound, kind: NotFound, code: "company_invitee_not_found"},
		{name: "invalid", source: domain.ErrInvalid, kind: InvalidArgument, code: "company_invitee_invalid"},
		{name: "inactive state", source: domain.ErrState, kind: FailedPrecondition, code: "company_invitee_inactive"},
		{name: "cancel", source: context.Canceled, kind: Canceled, code: "company_identity_lookup_canceled"},
		{name: "timeout", source: context.DeadlineExceeded, kind: DeadlineExceeded, code: "company_identity_lookup_timeout"},
		{name: "dependency unavailable", source: errors.New("offline"), kind: Unavailable, code: "company_identity_directory_unavailable"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := test.source
			if source != nil {
				source = fmt.Errorf("adapter: %w", source)
			}
			result := IdentityDirectory("verify recipient", source)
			if source == nil {
				require.NoError(t, result)
				return
			}
			var app *Error
			require.ErrorAs(t, result, &app)
			require.Equal(t, string(test.kind), app.Category())
			require.Equal(t, test.code, app.Code())
			require.ErrorIs(t, result, test.source)
		})
	}
}
