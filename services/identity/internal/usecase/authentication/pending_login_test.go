package authentication

import (
	"context"
	"testing"

	"github.com/google/uuid"
	identity "github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/stretchr/testify/require"
)

type pendingAccounts struct {
	*registrationIdentityRepository
}

func (r pendingAccounts) GetByEmail(context.Context, identity.EmailAddress) (*identity.Identity, error) {
	return r.created, nil
}

func TestPendingRegistrationCannotLogIn(t *testing.T) {
	f := newRegistrationFixture()
	now := f.service.clock.Now()
	address := "test@example.com"
	account, err := identity.NewWithEmail(identity.ID(uuid.New()), identity.EmailID(uuid.New()), identity.EmailAddress(address), now)
	require.NoError(t, err)
	f.identities.created = account
	f.service.identities = pendingAccounts{f.identities}

	_, err = f.service.AuthenticateWithPassword(t.Context(), AuthenticateWithPasswordInput{AuthorizationTransactionID: f.transaction.ID.UUID(), Email: &address, Password: "original-password"})
	require.Error(t, err)
	require.Zero(t, f.verifications.emailCalls)
}
