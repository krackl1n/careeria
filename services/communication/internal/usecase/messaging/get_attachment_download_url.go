package messaging

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) GetAttachmentDownloadURL(ctx context.Context, actorID, conversationID, messageID, attachmentID uuid.UUID) (attachment.Download, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return attachment.Download{}, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return attachment.Download{}, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.DownloadAttachment); err != nil {
		return attachment.Download{}, apperr.Access("authorize DownloadAttachment", err)
	}

	var selected attachment.Attachment
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		p, err := current.RequireRead(actorID)
		if err != nil {
			return apperr.Access("check current participation", err)
		}

		m, err := s.messages.Lock(tx, messageID)
		if err != nil {
			return err
		}

		if m.ConversationID != conversationID {
			return apperr.Access("check message scope", domain.ErrNotFound)
		}

		if err := p.RequireSequence(m.Sequence); err != nil {
			return apperr.Access("check message visibility", err)
		}

		if err := m.RequireContent(); err != nil {
			return err
		}

		for _, a := range m.Attachments {
			if a.ID == attachmentID {
				selected = a
				return nil
			}
		}

		return domain.ErrNotFound
	})
	if err != nil {
		return attachment.Download{}, apperr.Dependency("authorize attachment transaction", err)
	}

	result, err := s.downloads.Download(ctx, actorID, conversationID, messageID, selected)
	if err != nil {
		return attachment.Download{}, apperr.Dependency("obtain attachment URL", err)
	}

	if err := result.Validate(s.clock.Now()); err != nil {
		return attachment.Download{}, apperr.New(apperr.Internal, "communication_download_invalid", "file service returned an invalid download link", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, resource, access.DownloadAttachment); err != nil {
		return attachment.Download{}, apperr.Access("recheck download permission", err)
	}

	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		p, err := current.RequireRead(actorID)
		if err != nil {
			return apperr.Access("recheck download participation", err)
		}

		m, err := s.messages.GetByID(tx, messageID)
		if err != nil {
			return err
		}

		if m.ConversationID != conversationID {
			return domain.ErrNotFound
		}

		if err := p.RequireSequence(m.Sequence); err != nil {
			return apperr.Access("recheck download visibility", err)
		}

		if err := m.RequireContent(); err != nil {
			return err
		}

		for _, a := range m.Attachments {
			if a.ID == selected.ID && a.BindingID == selected.BindingID {
				return nil
			}
		}

		return domain.ErrNotFound
	})
	if err != nil {
		return attachment.Download{}, apperr.Dependency("recheck attachment after signing", err)
	}

	return result, nil
}
