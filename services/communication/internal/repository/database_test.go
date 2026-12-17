package repository_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/krackl1n/careeria/migration"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/communication/db"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	conversationdomain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	messagedomain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/repository/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/repository/communicationview"
	"github.com/krackl1n/careeria/services/communication/internal/repository/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/repository/creationrequest"
	"github.com/krackl1n/careeria/services/communication/internal/repository/message"
	"github.com/krackl1n/careeria/services/communication/internal/repository/outbox"
	"github.com/krackl1n/careeria/services/communication/internal/repository/reaction"
	receiptrepo "github.com/krackl1n/careeria/services/communication/internal/repository/readreceipt"
	operationrepo "github.com/krackl1n/careeria/services/communication/internal/repository/sendoperation"
	"github.com/krackl1n/careeria/txmanager"
)

type database struct {
	client        *postgres.Client
	tx            *txmanager.Manager[pgx.Tx]
	conversations *conversation.PostgresRepository
	messages      *message.PostgresRepository
	operations    *operationrepo.PostgresRepository
	receipts      *receiptrepo.PostgresRepository
	reactions     *reaction.PostgresRepository
	jobs          *attachmentcleanup.PostgresRepository
	views         *communicationview.PostgresRepository
	requests      *creationrequest.PostgresRepository
	outbox        *outbox.PostgresRepository
	now           time.Time
	dsn           string
}

func newDatabase(t *testing.T) *database {
	t.Helper()
	dsn := os.Getenv("COMMUNICATION_TEST_DSN")
	if dsn == "" {
		t.Skip("COMMUNICATION_TEST_DSN is not set")
	}

	ctx := t.Context()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = admin.Close(context.Background())
	})
	name := "communication_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
	})
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}

	parsed.Path = "/" + name
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := migration.Config{DSN: parsed.String(), ServiceName: "communication", Timeout: time.Minute, FS: db.Migrations()}
	for range 2 {
		if err := migration.Run(ctx, logger, cfg, migration.CommandUp); err != nil {
			t.Fatal(err)
		}
	}

	port := 5432
	if parsed.Port() != "" {
		port, err = strconv.Atoi(parsed.Port())
		if err != nil {
			t.Fatal(err)
		}
	}

	password, _ := parsed.User.Password()
	client, err := postgres.New(
		ctx,
		postgres.Config{
			Connection: postgres.ConnectionConfig{
				Host:     parsed.Hostname(),
				Port:     port,
				User:     parsed.User.Username(),
				Password: password,
				Database: name,
				SSLMode:  "disable",
			},
			MaxConns:          8,
			MinConns:          1,
			MaxConnLifetime:   time.Hour,
			MaxConnIdleTime:   time.Minute,
			HealthCheckPeriod: time.Minute,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = client.Close()
	})
	return &database{
		client:        client,
		tx:            txmanager.New[pgx.Tx](client),
		conversations: conversation.NewPostgresRepository(client),
		messages:      message.NewPostgresRepository(client),
		operations:    operationrepo.NewPostgresRepository(client),
		receipts:      receiptrepo.NewPostgresRepository(client),
		reactions:     reaction.NewPostgresRepository(client),
		jobs:          attachmentcleanup.NewPostgresRepository(client),
		views:         communicationview.NewPostgresRepository(client),
		requests:      creationrequest.NewPostgresRepository(client),
		outbox:        outbox.NewPostgresRepository(client),
		now:           time.Now().UTC().Truncate(time.Microsecond),
		dsn:           parsed.String(),
	}
}

func requireError(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}

	var driver *pgconn.PgError
	if errors.As(got, &driver) {
		t.Fatalf("driver error escaped: %v", got)
	}
}

func limits() policy.Messaging {
	return policy.Messaging{
		AllowedFilePurposes: []string{"message_attachment"},
		MaxTextRunes:        4000,
		MaxAttachments:      10,
		MaxAttachmentBytes:  50 << 20,
		EditWindow:          24 * time.Hour,
		AllowedMIMETypes:    []string{"application/pdf"},
		EmojiCodes:          []string{"LIKE"},
	}
}

func (d *database) storedConversation(t *testing.T) *conversationdomain.Conversation {
	t.Helper()
	owner, peer := uuid.New(), uuid.New()
	entity, err := conversationdomain.NewContext(
		uuid.New(),
		uuid.New(),
		owner,
		conversationdomain.Application,
		[]uuid.UUID{owner, peer},
		policy.Conversation{MaxParticipants: 10},
		d.now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := d.tx.Do(t.Context(), func(ctx context.Context) error {
		return d.conversations.Create(ctx, entity, uuid.New(), "create-hash")
	}); err != nil {
		t.Fatal(err)
	}

	return entity
}

func (d *database) send(
	t *testing.T,
	c *conversationdomain.Conversation,
	sender uuid.UUID,
	text string,
	reply *messagedomain.Reference,
) *messagedomain.Message {
	t.Helper()
	var result *messagedomain.Message
	err := d.tx.Do(t.Context(), func(ctx context.Context) error {
		var err error
		result, err = d.storeText(ctx, c.ID, sender, text, reply)
		return err
	})
	requireError(t, err, nil)
	return result
}

func (d *database) sendWithAttachments(t *testing.T, c *conversationdomain.Conversation, sender uuid.UUID, count int) *messagedomain.Message {
	t.Helper()
	var result *messagedomain.Message
	err := d.tx.Do(t.Context(), func(ctx context.Context) error {
		var err error
		result, err = d.storeMessage(ctx, c.ID, sender, "", nil, count)
		return err
	})
	requireError(t, err, nil)
	return result
}

func (d *database) storeText(ctx context.Context, id, sender uuid.UUID, text string, reply *messagedomain.Reference) (*messagedomain.Message, error) {
	return d.storeMessage(ctx, id, sender, text, reply, 0)
}

func (d *database) storeMessage(ctx context.Context, id, sender uuid.UUID, text string, reply *messagedomain.Reference, count int) (*messagedomain.Message, error) {
	current, err := d.conversations.Lock(ctx, id)
	if err != nil {
		return nil, err
	}

	before := current.Version
	sequence, err := current.AllocateSequence(sender, before, d.now)
	if err != nil {
		return nil, err
	}

	if err := d.conversations.Update(ctx, current, before); err != nil {
		return nil, err
	}

	replyID := uuid.Nil
	if reply != nil {
		replyID = reply.ID
	}

	reservations := make([]reservation.Reservation, 0, count)
	for range count {
		r, err := reservation.New(uuid.New(), uuid.New(), uuid.New(), uuid.New())
		if err != nil {
			return nil, err
		}

		reservations = append(reservations, r)
	}

	op, err := sendoperation.New(uuid.New(), id, sender, uuid.New(), "send-hash", text, replyID, reservations, limits(), d.now)
	if err != nil {
		return nil, err
	}

	if err := d.operations.Create(ctx, op); err != nil {
		return nil, err
	}

	files := make([]attachment.Attachment, 0, count)
	for _, r := range reservations {
		a, err := attachment.New(
			r.AttachmentID,
			op.MessageID,
			r.FileID,
			uuid.New(),
			r.BindOperationID,
			r.ReleaseOperationID,
			"файл.pdf",
			"application/pdf",
			100,
			d.now,
		)
		if err != nil {
			return nil, err
		}

		if _, err := op.RecordBinding(a, d.now); err != nil {
			return nil, err
		}

		files = append(files, a)
	}

	if err := op.MarkReady(limits(), d.now); err != nil {
		return nil, err
	}

	result, err := messagedomain.New(op.MessageID, id, sender, sequence, text, reply, files, limits(), d.now)
	if err != nil {
		return nil, err
	}

	if err := d.messages.Create(ctx, result, op.ID); err != nil {
		return nil, err
	}

	if err := op.Commit(result, d.now); err != nil {
		return nil, err
	}

	if err := d.operations.Update(ctx, op, 1); err != nil {
		return nil, err
	}

	receipt, err := readreceipt.New(id, sender, d.now)
	if err != nil {
		return nil, err
	}

	p, err := current.Participant(sender)
	if err != nil {
		return nil, err
	}

	if _, err := receipt.Advance(result.Reference(), p.VisibleFromSequence, d.now); err != nil {
		return nil, err
	}

	if _, err := d.receipts.Save(ctx, receipt); err != nil {
		return nil, err
	}

	err = d.outbox.Create(
		ctx,
		uuid.New(),
		uuid.New(),
		result.ID,
		id,
		"Message",
		"MessageSent",
		result.Version,
		[]byte(`{"kind":"MessageSent"}`),
		d.now,
	)
	return result, err
}
