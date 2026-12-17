package oauth

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	identitydomain "github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	identityprofile "github.com/krackl1n/careeria/services/identity/internal/domain/identityprofile"
	oauthdomain "github.com/krackl1n/careeria/services/identity/internal/domain/oauth"
	sessiondomain "github.com/krackl1n/careeria/services/identity/internal/domain/session"
	accesstoken "github.com/krackl1n/careeria/services/identity/internal/service/accesstoken"
)

func sessionService(t *testing.T) *Service {
	t.Helper()
	now := exchangeTestTime()
	client := newExchangeClient(t, now)
	identity := newUserInfoIdentity(t, now)
	session := newSessionForIdentity(t, identity.ID, client.ID, now, []oauthdomain.Scope{"openid"})
	profile, err := identityprofile.New(identity.ID, "Test", "User", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	s := &Service{accessTokenVerifier: accessTokenVerifierStub{token: accesstoken.VerifiedToken{IdentityID: identity.ID, SessionID: session.ID, ClientID: client.ClientID, Scopes: session.Scopes}}, sessions: &sessionRepositoryStub{entity: session}, oauthClients: &oauthClientRepositoryStub{client: client}, identities: identityRepositoryStub{entity: identity}, identityProfiles: identityProfileRepositoryStub{entity: profile}, tx: &transactionManagerStub{}, clock: clockStub{now: now}}
	setEventDependencies(s)
	return s
}

func TestGetIdentitySession(t *testing.T) {
	for _, tc := range []struct {
		name    string
		change  func(*Service)
		success bool
	}{
		{name: "valid session", success: true},
		{name: "invalid token", change: func(s *Service) { s.accessTokenVerifier = accessTokenVerifierStub{err: accesstoken.ErrInvalidToken} }},
		{name: "missing session", change: func(s *Service) { s.sessions = &sessionErrorRepository{err: sessiondomain.ErrNotFound} }},
		{name: "foreign session", change: func(s *Service) {
			s.sessions.(*sessionRepositoryStub).entity.IdentityID = identitydomain.ID(uuid.New())
		}},
		{name: "logged out", change: func(s *Service) { _ = s.sessions.(*sessionRepositoryStub).entity.Revoke("logout", s.clock.Now()) }},
		{name: "storage outage", change: func(s *Service) { s.sessions = &sessionErrorRepository{err: errors.New("offline")} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := sessionService(t)
			if tc.change != nil {
				tc.change(s)
			}
			out, err := s.GetIdentitySession(context.Background(), "access")
			if (err == nil) != tc.success {
				t.Fatalf("error=%v", err)
			}
			if tc.success && (out.Session.IdentityID != out.Identity.ID || out.Session.OAuthClientID != out.Client.ID) {
				t.Fatal("inconsistent session")
			}
		})
	}
}

func TestLogoutIdentitySession(t *testing.T) {
	for _, tc := range []struct {
		name    string
		invalid bool
		repeat  bool
	}{{name: "logout"}, {name: "idempotent logout", repeat: true}, {name: "invalid token", invalid: true}} {
		t.Run(tc.name, func(t *testing.T) {
			s := sessionService(t)
			if tc.invalid {
				s.accessTokenVerifier = accessTokenVerifierStub{err: accesstoken.ErrInvalidToken}
			}
			err := s.LogoutIdentitySession(t.Context(), "access")
			if (err != nil) != tc.invalid {
				t.Fatalf("error=%v", err)
			}
			if tc.invalid {
				return
			}
			if s.sessions.(*sessionRepositoryStub).entity.RevokedAt == nil {
				t.Fatal("session not revoked")
			}
			if tc.repeat {
				if err := s.LogoutIdentitySession(t.Context(), "access"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.GetIdentitySession(t.Context(), "access"); err == nil {
				t.Fatal("revoked session still usable")
			}
		})
	}
}

type sessionErrorRepository struct {
	sessionRepositoryStub
	err error
}

func (s *sessionErrorRepository) Get(context.Context, sessiondomain.ID) (*sessiondomain.Session, error) {
	return nil, s.err
}
