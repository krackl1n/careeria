package oauth

import (
	"context"
	"errors"
	"fmt"
	accesstokenservice "github.com/krackl1n/careeria/services/identity/internal/service/accesstoken"

	identitydomain "github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/domain/readmodel"
	sessiondomain "github.com/krackl1n/careeria/services/identity/internal/domain/session"
)

func (s *Service) GetIdentitySession(ctx context.Context, accessToken string) (readmodel.IdentitySession, error) {
	token, err := s.accessTokenVerifier.Verify(ctx, accessToken)
	if err != nil {
		if errors.Is(err, accesstokenservice.ErrInvalidToken) {
			return readmodel.IdentitySession{}, invalidAccessToken(err)
		}
		return readmodel.IdentitySession{}, fmt.Errorf("verify session token: %w", err)
	}
	var result readmodel.IdentitySession
	err = s.tx.Do(ctx, func(txCtx context.Context) error {
		session, err := s.sessions.Get(txCtx, token.SessionID)
		if err != nil {
			return fmt.Errorf("read current session: %w", err)
		}
		if session.IdentityID != token.IdentityID || !scopesBelongToSession(token.Scopes, session.Scopes) {
			return invalidAccessToken(errors.New("session does not match access token"))
		}
		if err := session.ValidateForUse(s.clock.Now()); err != nil {
			return invalidAccessToken(err)
		}
		client, err := s.oauthClients.GetByClientID(txCtx, token.ClientID)
		if err != nil {
			return fmt.Errorf("read session client: %w", err)
		}
		if client.ID != session.OAuthClientID {
			return invalidAccessToken(errors.New("session client mismatch"))
		}
		identity, err := s.identities.Get(txCtx, token.IdentityID)
		if err != nil {
			return fmt.Errorf("read session identity: %w", err)
		}
		if identity.Status != identitydomain.StatusActive {
			return invalidAccessToken(identitydomain.ErrInvalidStatus)
		}
		profile, err := s.identityProfiles.Get(txCtx, token.IdentityID)
		if err != nil {
			return fmt.Errorf("read session profile: %w", err)
		}
		result = readmodel.IdentitySession{Session: session, Identity: identity, Profile: profile, Client: client}
		return nil
	})
	if errors.Is(err, sessiondomain.ErrNotFound) || errors.Is(err, identitydomain.ErrNotFound) {
		err = invalidAccessToken(err)
	}
	if err != nil {
		return readmodel.IdentitySession{}, fmt.Errorf("get identity session: %w", err)
	}
	return result, nil
}
