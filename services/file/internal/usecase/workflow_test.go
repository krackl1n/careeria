package usecase_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/usecase/filebinding"
	"github.com/krackl1n/careeria/services/file/internal/usecase/filecheck"
	"github.com/krackl1n/careeria/services/file/internal/usecase/filecleanup"
	"github.com/krackl1n/careeria/services/file/internal/usecase/fileupload"
	"github.com/krackl1n/careeria/txmanager"
)

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time          { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *testClock) Advance(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.now = c.now.Add(d) }

type testIDs struct{}

func (testIDs) New() uuid.UUID { return uuid.New() }

type testHasher struct{}

func (testHasher) Hash(values ...any) (string, error) {
	raw, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(raw)
	return hex.EncodeToString(hash[:]), nil
}

type testPolicies struct{}

func (testPolicies) ForPurpose(purpose string) (policy.Content, error) {
	if purpose != "resume" {
		return policy.Content{}, domain.ErrInvalid
	}
	return policy.Content{MaxSizeBytes: 1024, AllowedMIMETypes: []string{"application/pdf"}, SecurityChecks: []check.Type{check.Antivirus}}, nil
}

type testBackoff struct{}

func (testBackoff) Delay(int) time.Duration { return time.Second }

type fakeExternal struct {
	mu           sync.Mutex
	denied       bool
	beginErr     error
	completeErr  error
	inspectErr   error
	scanErr      error
	purgeErr     error
	purgeEmpty   bool
	excessiveURL bool
	scanOutcome  check.Outcome
	metadata     content.Metadata
	ensured      int
	completed    int
	scanned      int
	purged       int
	downloaded   storage.Object
	onComplete   func()
	onScan       func()
	onPurge      func()
	beforeSign   func()
}

func (e *fakeExternal) outside(ctx context.Context) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); ok {
		return errors.New("external call inside SQL transaction")
	}
	return ctx.Err()
}

func (e *fakeExternal) Authorize(ctx context.Context, _ access.Caller, _ access.Resource, _ access.Action) error {
	if err := e.outside(ctx); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.denied {
		return domain.ErrForbidden
	}
	return nil
}

func (e *fakeExternal) EnsureMultipart(ctx context.Context, m storage.Multipart) (string, error) {
	if err := e.outside(ctx); err != nil {
		return "", err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.ensured++
	if e.beginErr != nil {
		return "", e.beginErr
	}
	return "multipart-" + m.OperationID.String(), nil
}

func (e *fakeExternal) CompleteMultipart(ctx context.Context, m storage.Multipart) (storage.Object, error) {
	if err := e.outside(ctx); err != nil {
		return storage.Object{}, err
	}
	e.mu.Lock()
	e.completed++
	err := e.completeErr
	hook := e.onComplete
	e.mu.Unlock()
	if hook != nil {
		hook()
	}
	return storage.Object{Key: m.ObjectKey, VersionID: "immutable-v1"}, err
}

func (e *fakeExternal) SignUploadPart(ctx context.Context, m storage.Multipart, n int32, deadline time.Time) (storage.SignedURL, error) {
	if err := e.outside(ctx); err != nil {
		return storage.SignedURL{}, err
	}
	e.mu.Lock()
	hook := e.beforeSign
	excessive := e.excessiveURL
	e.mu.Unlock()
	if hook != nil {
		hook()
	}
	if excessive {
		deadline = deadline.Add(time.Second)
	}
	return storage.SignedURL{URL: fmt.Sprintf("https://storage.example/%s/%d", m.ObjectKey, n), ExpiresAt: deadline}, nil
}

func (e *fakeExternal) SignDownload(ctx context.Context, o storage.Object, deadline time.Time) (storage.SignedURL, error) {
	if err := e.outside(ctx); err != nil {
		return storage.SignedURL{}, err
	}
	e.mu.Lock()
	e.downloaded = o
	e.mu.Unlock()
	return storage.SignedURL{URL: "https://storage.example/download", ExpiresAt: deadline}, nil
}

func (e *fakeExternal) Inspect(ctx context.Context, o storage.Object) (content.Metadata, error) {
	if err := e.outside(ctx); err != nil {
		return content.Metadata{}, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.metadata, e.inspectErr
}

func (e *fakeExternal) Check(ctx context.Context, o storage.Object, kind check.Type, id uuid.UUID) (check.Outcome, error) {
	if err := e.outside(ctx); err != nil {
		return check.Outcome{}, err
	}
	e.mu.Lock()
	e.scanned++
	hook := e.onScan
	outcome, err := e.scanOutcome, e.scanErr
	e.mu.Unlock()
	if hook != nil {
		hook()
	}
	return outcome, err
}

func (e *fakeExternal) Purge(ctx context.Context, key string) (bool, error) {
	if err := e.outside(ctx); err != nil {
		return false, err
	}
	e.mu.Lock()
	e.purged++
	hook := e.onPurge
	empty, err := e.purgeEmpty, e.purgeErr
	e.mu.Unlock()
	if hook != nil {
		hook()
	}
	return empty, err
}

type workflow struct {
	d        *database
	clock    *testClock
	external *fakeExternal
	caller   access.Caller
	upload   *fileupload.Service
	binding  *filebinding.Service
	check    *filecheck.Service
	cleanup  *filecleanup.Service
}

func newWorkflow(t *testing.T) *workflow {
	t.Helper()
	d := newDatabase(t)
	clock := &testClock{now: d.now}
	e := &fakeExternal{
		purgeEmpty:  true,
		scanOutcome: check.Outcome{Status: check.Passed},
		metadata:    content.Metadata{MIMEType: "application/pdf", SizeBytes: 42, SHA256: strings.Repeat("a", 64)},
	}
	ids := testIDs{}
	upload, err := fileupload.NewService(
		d.files,
		d.sessions,
		d.bindings,
		d.jobs,
		d.tx,
		e,
		testPolicies{},
		e,
		testHasher{},
		clock,
		ids,
		fileupload.Config{SessionTTL: time.Hour, UploadURLTTL: time.Minute},
		policy.Retention{WriteGrace: time.Minute},
	)
	requireError(t, err, nil)
	binding, err := filebinding.NewService(
		d.files,
		d.bindings,
		d.sessions,
		d.jobs,
		d.tx,
		e,
		e,
		clock,
		ids,
		filebinding.Config{DownloadURLTTL: time.Minute},
		policy.Retention{WriteGrace: time.Minute},
	)
	requireError(t, err, nil)
	checking, err := filecheck.NewService(
		d.files,
		d.sessions,
		d.bindings,
		d.checks,
		d.tx,
		testPolicies{},
		e,
		e,
		clock,
		ids,
		filecheck.Config{InspectionTimeout: time.Second},
	)
	requireError(t, err, nil)
	cleanup, err := filecleanup.NewService(
		d.files,
		d.sessions,
		d.bindings,
		d.jobs,
		d.tx,
		e,
		testBackoff{},
		clock,
		ids,
		filecleanup.Config{
			BatchSize:        10,
			MaxAttempts:      3,
			Lease:            time.Minute,
			OperationTimeout: time.Second,
			ReconcileAfter:   time.Minute,
		},
		policy.Retention{WriteGrace: time.Minute},
	)
	requireError(t, err, nil)
	return &workflow{
		d:        d,
		clock:    clock,
		external: e,
		caller:   access.Caller{IdentityID: uuid.New(), Service: "candidate"},
		upload:   upload,
		binding:  binding,
		check:    checking,
		cleanup:  cleanup,
	}
}

func (w *workflow) begin(t *testing.T) readmodel.Upload {
	t.Helper()
	u, signed, err := w.upload.BeginUpload(t.Context(), w.caller, uuid.New(), uuid.New(), "resume", "resume.pdf", "resume_version", uuid.New(), content.Declaration{})
	requireError(t, err, nil)
	if signed == nil {
		t.Fatal("first part was not issued")
	}
	return u
}

func (w *workflow) complete(t *testing.T) readmodel.Upload {
	t.Helper()
	u := w.begin(t)
	u, err := w.upload.CompleteUpload(t.Context(), w.caller, u.Session.ID, u.Session.Version, u.File.Version)
	requireError(t, err, nil)
	return u
}

func (w *workflow) ready(t *testing.T) readmodel.Upload {
	t.Helper()
	u := w.complete(t)
	_, err := w.check.CheckFile(t.Context(), u.Session.ID)
	requireError(t, err, nil)
	u, err = w.upload.GetUpload(t.Context(), w.caller, u.Session.ID)
	requireError(t, err, nil)
	return u
}
