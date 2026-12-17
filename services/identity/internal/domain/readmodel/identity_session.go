package readmodel

import (
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identityprofile"
	"github.com/krackl1n/careeria/services/identity/internal/domain/oauthclient"
	"github.com/krackl1n/careeria/services/identity/internal/domain/session"
)

type IdentitySession struct {
	Session  *session.Session
	Identity *identity.Identity
	Profile  *identityprofile.Profile
	Client   *oauthclient.OAuthClient
}
