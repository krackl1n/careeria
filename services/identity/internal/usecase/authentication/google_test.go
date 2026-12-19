package authentication

import (
	"context"
	"testing"

	"github.com/google/uuid"
	auth "github.com/krackl1n/careeria/services/identity/internal/domain/authentication"
	identity "github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/stretchr/testify/require"
)

type externalStub struct{ nonce string }

func (g *externalStub) Verify(_ context.Context, _, nonce string) (string, string, string, error) {
	g.nonce = nonce
	return "google-sub", "Иван", "Тестов", nil
}
func (g *externalStub) GetByExternalSubject(_ context.Context, _ identity.ExternalProvider, _ identity.ExternalSubject) (*identity.Identity, error) {
	return nil, identity.ErrNotFound
}
func TestGoogleRegistration(t *testing.T) {
	f := newRegistrationFixture()
	txn := transactionForNextStepTest()
	f.transaction.OAuthClientID = txn.OAuthClientID
	f.transaction.RequestedScopes = txn.RequestedScopes
	f.service.authenticationFlowFacts = &factsReaderStub{facts: factsForNextStepTest(t)}
	id := uuid.UUID(f.transaction.ID)
	_, err := f.service.AuthenticateWithGoogle(t.Context(), id, "token")
	require.Error(t, err)
	stub := &externalStub{}
	f.service.EnableGoogle(stub, stub)
	result, err := f.service.AuthenticateWithGoogle(t.Context(), id, "token")
	require.NoError(t, err)
	require.Equal(t, id.String(), stub.nonce)
	require.Equal(t, []auth.Method{auth.MethodGoogle}, result.AuthenticatedMethods)
	require.Empty(t, f.identities.created.Emails)
	require.Equal(t, identity.StatusActive, f.identities.created.Status)
	require.Equal(t, identity.ExternalSubject("google-sub"), f.identities.created.ExternalAccounts[0].Subject)
}
