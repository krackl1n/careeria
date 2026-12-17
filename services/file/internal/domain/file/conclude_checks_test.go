package file

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
)

func TestConcludeChecks(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  check.Status
		foreign bool
		want    State
		changed bool
		err     error
	}{
		{name: "ready", status: check.Passed, want: Ready, changed: true},
		{name: "technical error remains checking", status: check.Error, want: Checking},
		{name: "rejected", status: check.Failed, want: Rejected, changed: true},
		{name: "foreign version", status: check.Passed, foreign: true, want: Checking, err: domain.ErrObjectVersion},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			f, err := New(uuid.New(), uuid.New(), "resume", "resume.pdf", "object-key", content.Declaration{}, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := f.BeginChecking("version-1", now); err != nil {
				t.Fatal(err)
			}
			p := policy.Content{MaxSizeBytes: 100, AllowedMIMETypes: []string{"application/pdf"}, SecurityChecks: []check.Type{check.Antivirus}}
			var results []*check.Check
			for _, kind := range p.RequiredChecks() {
				c, err := check.New(uuid.New(), f.ID, uuid.New(), kind, f.StorageVersionID, now)
				if err != nil {
					t.Fatal(err)
				}
				if err := c.Start(now); err != nil {
					t.Fatal(err)
				}
				status, code := check.Passed, ""
				if kind == check.Antivirus {
					status = tc.status
					if status != check.Passed {
						code = "SCANNER_RESULT"
					}
				}
				if err := c.Finish(status, code, now); err != nil {
					t.Fatal(err)
				}
				if tc.foreign {
					c.ObjectVersionID = "version-2"
				}
				results = append(results, c)
			}
			changed, err := f.ConcludeChecks(content.Metadata{MIMEType: "application/pdf", SizeBytes: 42, SHA256: strings.Repeat("a", 64)}, results, p, now)
			if !errors.Is(err, tc.err) || changed != tc.changed || f.State != tc.want {
				t.Fatalf("changed=%v, state=%s, error=%v", changed, f.State, err)
			}
		})
	}
}
