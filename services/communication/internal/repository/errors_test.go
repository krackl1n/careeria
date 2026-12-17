package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/services/communication/internal/repository/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/repository/message"
	"github.com/krackl1n/careeria/services/communication/internal/repository/outbox"
	"github.com/krackl1n/careeria/services/communication/internal/repository/reaction"
	"github.com/krackl1n/careeria/services/communication/internal/repository/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/repository/sendoperation"
)

func TestRepositoryErrorMapping(t *testing.T) {
	for _, tt := range []struct {
		name   string
		source error
		want   error
	}{
		{"duplicate", &pgconn.PgError{Code: "23505"}, domain.ErrAlreadyExists},
		{"reference", &pgconn.PgError{Code: "23503"}, repository.ErrInvalid},
		{"constraint", &pgconn.PgError{Code: "23514"}, repository.ErrInvalid},
		{"serialization", &pgconn.PgError{Code: "40001"}, domain.ErrConflict},
		{"canceled", context.Canceled, context.Canceled},
		{"deadline", context.DeadlineExceeded, context.DeadlineExceeded},
		{"unavailable", errors.New("connection interrupted"), repository.ErrUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			requireError(t, repository.Errors.Translate("test operation", tt.source), tt.want)
		})
	}
}

func TestMutationsRequireTransaction(t *testing.T) {
	ctx := t.Context()
	for _, tt := range []struct {
		name string
		call func() error
	}{
		{
			"create conversation",
			func() error {
				return conversation.NewPostgresRepository(nil).Create(ctx, nil, uuid.Nil, "")
			},
		},
		{
			"lock conversation",
			func() error {
				_, err := conversation.NewPostgresRepository(nil).Lock(ctx, uuid.Nil)
				return err
			},
		},
		{
			"update conversation",
			func() error {
				return conversation.NewPostgresRepository(nil).Update(ctx, nil, 1)
			},
		},
		{"create message", func() error {
			return message.NewPostgresRepository(nil).Create(ctx, nil, uuid.Nil)
		}},
		{
			"create send operation",
			func() error {
				return sendoperation.NewPostgresRepository(nil).Create(ctx, nil)
			},
		},
		{
			"save receipt",
			func() error {
				_, err := readreceipt.NewPostgresRepository(nil).Save(ctx, nil)
				return err
			},
		},
		{
			"create reaction",
			func() error {
				_, err := reaction.NewPostgresRepository(nil).Create(ctx, nil)
				return err
			},
		},
		{
			"delete reaction",
			func() error {
				_, err := reaction.NewPostgresRepository(nil).Delete(ctx, uuid.Nil, uuid.Nil, "")
				return err
			},
		},
		{
			"create event",
			func() error {
				return outbox.NewPostgresRepository(nil).Create(ctx, uuid.Nil, uuid.Nil, uuid.Nil, uuid.Nil, "", "", 0, nil, time.Time{})
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			requireError(t, tt.call(), repository.ErrTransactionRequired)
		})
	}
}
