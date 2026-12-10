package invitation

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) ListExpired(ctx context.Context, now time.Time, limit int, cursor *readmodel.Cursor) (readmodel.InvitationPage, error) {
	if now.IsZero() || limit < 1 || limit == math.MaxInt {
		return readmodel.InvitationPage{}, fmt.Errorf("invitation.ListExpired: %w", repository.ErrInvalid)
	}

	var beforeTime *time.Time
	var beforeID *uuid.UUID
	if cursor != nil {
		if cursor.Time.IsZero() || cursor.ID == uuid.Nil {
			return readmodel.InvitationPage{}, fmt.Errorf("invitation.ListExpired: %w: invalid cursor", repository.ErrInvalid)
		}
		beforeTime = &cursor.Time
		beforeID = &cursor.ID
	}

	const query = `
SELECT
 id,
 company_id,
 invitee_identity_id,
 proposed_role,
 status,
 invited_by,
 expires_at,
 accepted_at,
 version,
 created_at,
 updated_at
FROM public.company_invitations
WHERE status = 'PENDING'
  AND expires_at <= $1
  AND ($2::timestamptz IS NULL OR (expires_at,id) > ($2,$3::uuid))
ORDER BY expires_at ASC,id ASC
LIMIT $4
`

	rows, err := r.client.Executor(ctx).Query(ctx, query, now, beforeTime, beforeID, limit+1)
	if err != nil {
		return readmodel.InvitationPage{}, repository.Errors.Translate("invitation.ListExpired", err)
	}
	defer rows.Close()
	page := readmodel.InvitationPage{Invitations: make([]*invitation.Invitation, 0)}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.InvitationPage{}, repository.Errors.Translate("invitation.ListExpired", err)
		}
		page.Invitations = append(page.Invitations, toDomain(m))
	}

	if err := rows.Err(); err != nil {
		return readmodel.InvitationPage{}, repository.Errors.Translate("invitation.ListExpired", err)
	}

	if len(page.Invitations) > limit {
		page.Invitations = page.Invitations[:limit]
		last := page.Invitations[limit-1]
		page.Next = &readmodel.Cursor{Time: last.ExpiresAt, ID: last.ID}
	}

	return page, nil
}
