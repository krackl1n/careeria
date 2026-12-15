package oauth

import (
	"context"
	"errors"
	"fmt"
	accesstokenservice "github.com/krackl1n/careeria/services/identity/internal/service/accesstoken"

	sessiondomain "github.com/krackl1n/careeria/services/identity/internal/domain/session"
)

func (s *Service) LogoutIdentitySession(ctx context.Context, accessToken string) error {
	token, err := s.accessTokenVerifier.Verify(ctx, accessToken)
	if err != nil {
		if errors.Is(err, accesstokenservice.ErrInvalidToken) {
			return invalidAccessToken(err)
		}
		return fmt.Errorf("verify logout token: %w", err)
	}
	return s.tx.Do(ctx, func(txCtx context.Context) error {
		session, err := s.sessions.Get(txCtx, token.SessionID)
		if err != nil {
			if errors.Is(err, sessiondomain.ErrNotFound) {
				return invalidAccessToken(err)
			}
			return fmt.Errorf("read logout session: %w", err)
		}
		if session.IdentityID != token.IdentityID {
			return invalidAccessToken(sessiondomain.ErrNotFound)
		}
		client, err := s.oauthClients.GetByClientID(txCtx, token.ClientID)
		if err != nil {
			return fmt.Errorf("read logout client: %w", err)
		}
		if client.ID != session.OAuthClientID {
			return invalidAccessToken(sessiondomain.ErrNotFound)
		}
		if session.RevokedAt != nil {
			return nil
		}
		now := s.clock.Now()
		if err := session.Revoke("user_logout", now); err != nil {
			return fmt.Errorf("revoke current session: %w", err)
		}
		if err := s.sessions.Update(txCtx, session); err != nil {
			return fmt.Errorf("save logged out session: %w", err)
		}
		message, err := s.events.Create(sessiondomain.EventTypeRevoked, sessiondomain.AggregateType, session.ID.UUID(), nil, sessiondomain.RevokedEvent{SessionID: session.ID.UUID(), IdentityID: session.IdentityID.UUID(), OAuthClientID: session.OAuthClientID.UUID(), Reason: *session.RevokeReason, RevokedAt: now}, now)
		if err != nil {
			return fmt.Errorf("prepare logout event: %w", err)
		}
		if err := s.outbox.Create(txCtx, message); err != nil {
			return fmt.Errorf("save logout event: %w", err)
		}
		return nil
	})
}
