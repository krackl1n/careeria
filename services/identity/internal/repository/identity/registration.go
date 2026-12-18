package identity

import (
	"context"
	"fmt"
	identitydomain "github.com/krackl1n/careeria/services/identity/internal/domain/identity"
)

// DiscardRegistration runs inside the registration transaction. A failed
// replacement must leave the previous challenge usable.
func (r *PostgresRepository) DiscardRegistration(ctx context.Context, email *identitydomain.EmailAddress, phone *identitydomain.PhoneNumber) error {
	if (email == nil) == (phone == nil) {
		return fmt.Errorf("expected exactly one registration contact")
	}
	return r.discard(ctx, email, phone, false)
}

func (r *PostgresRepository) DeleteExpiredRegistrations(ctx context.Context) error {
	return r.discard(ctx, nil, nil, true)
}

// Lock challenges first, in the same order as verification. Recheck status
// on DELETE in case another transaction has already activated the identity.
func (r *PostgresRepository) discard(ctx context.Context, email *identitydomain.EmailAddress, phone *identitydomain.PhoneNumber, expiredOnly bool) error {
	_, err := r.client.Executor(ctx).Exec(ctx, `
 WITH candidates AS MATERIALIZED (
 SELECT i.id FROM public.identities i
 JOIN public.identity_password_credentials p ON p.identity_id=i.id
 WHERE i.status='pending' AND i.deleted_at IS NULL
 AND NOT EXISTS (SELECT FROM public.sessions WHERE identity_id=i.id)
 AND NOT EXISTS (SELECT FROM public.external_identity_accounts WHERE identity_id=i.id)
 AND NOT EXISTS (SELECT FROM public.identity_emails WHERE identity_id=i.id AND verified_at IS NOT NULL)
 AND NOT EXISTS (SELECT FROM public.identity_phones WHERE identity_id=i.id AND verified_at IS NOT NULL)
 AND (
 EXISTS (SELECT FROM public.identity_emails e JOIN public.email_verification_challenges c ON c.email_id=e.id
 WHERE e.identity_id=i.id AND e.deleted_at IS NULL AND ($3 OR e.email=$1) FOR UPDATE OF c)
 OR EXISTS (SELECT FROM public.identity_phones t JOIN public.phone_verification_challenges c ON c.phone_id=t.id
 WHERE t.identity_id=i.id AND t.deleted_at IS NULL AND ($3 OR t.phone=$2) FOR UPDATE OF c)
 )
 AND (NOT $3 OR (
 NOT EXISTS (SELECT FROM public.identity_emails e JOIN public.email_verification_challenges c ON c.email_id=e.id
 WHERE e.identity_id=i.id AND c.expires_at>now() AND c.revoked_at IS NULL AND c.consumed_at IS NULL AND c.attempts<c.max_attempts)
 AND NOT EXISTS (SELECT FROM public.identity_phones t JOIN public.phone_verification_challenges c ON c.phone_id=t.id
 WHERE t.identity_id=i.id AND c.expires_at>now() AND c.revoked_at IS NULL AND c.consumed_at IS NULL AND c.attempts<c.max_attempts)
 ))
 LIMIT 200
 )
 DELETE FROM public.identities i USING candidates WHERE i.id=candidates.id AND i.status='pending'`, email, phone, expiredOnly)
	if err != nil {
		return fmt.Errorf("discard pending registrations: %w", err)
	}
	return nil
}
