package invitation

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) List(
	ctx context.Context,
	companyID uuid.UUID,
	statuses []domain.Status,
	limit int,
	cursor *readmodel.Cursor,
) (readmodel.InvitationPage, error) {
	if companyID == uuid.Nil || len(statuses) == 0 || limit < 1 || limit == math.MaxInt {
		return readmodel.InvitationPage{}, fmt.Errorf("invitation.List: %w", repository.ErrInvalid)
	}
	for _, status := range statuses {
		if !status.Valid() {
			return readmodel.InvitationPage{}, fmt.Errorf("invitation.List: %w: unknown status", repository.ErrInvalid)
		}
	}

	var beforeTime *time.Time
	var beforeID *uuid.UUID
	if cursor != nil {
		if cursor.Time.IsZero() || cursor.ID == uuid.Nil {
			return readmodel.InvitationPage{}, fmt.Errorf("invitation.List: %w: invalid cursor", repository.ErrInvalid)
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
WHERE company_id = $1
  AND status = ANY($2::text[])
  AND ($3::timestamptz IS NULL OR (created_at,id) < ($3,$4::uuid))
ORDER BY created_at DESC,id DESC
LIMIT $5
`

	rows, err := r.client.Executor(ctx).Query(ctx, query, companyID, postgres.Strings(statuses), beforeTime, beforeID, limit+1)
	if err != nil {
		return readmodel.InvitationPage{}, repository.Errors.Translate("invitation.List", err)
	}
	defer rows.Close()
	page := readmodel.InvitationPage{Invitations: make([]*domain.Invitation, 0)}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.InvitationPage{}, repository.Errors.Translate("invitation.List", err)
		}
		page.Invitations = append(page.Invitations, toDomain(m))
	}

	if err := rows.Err(); err != nil {
		return readmodel.InvitationPage{}, repository.Errors.Translate("invitation.List", err)
	}

	if len(page.Invitations) > limit {
		page.Invitations = page.Invitations[:limit]
		last := page.Invitations[limit-1]
		page.Next = &readmodel.Cursor{Time: last.CreatedAt, ID: last.ID}
	}

	return page, nil
}
