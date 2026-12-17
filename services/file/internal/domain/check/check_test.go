package check

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func TestFinish(t *testing.T) {
	for _, tt := range []struct {
		name    string
		outcome Status
		code    string
		want    error
	}{
		{"passed", Passed, "", nil},
		{"scanner timeout", Error, "SCANNER_TIMEOUT", nil},
		{"malware", Failed, "MALWARE_DETECTED", nil},
		{"private scanner output", Error, "scanner at 10.1.1.1 failed", domain.ErrInvalid},
		{"missing rejection reason", Failed, "", domain.ErrInvalid},
		{"invalid outcome", Running, "", domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now().UTC()
			c, err := New(uuid.New(), uuid.New(), uuid.New(), Antivirus, "v1", now)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.Start(now); err != nil {
				t.Fatal(err)
			}
			err = c.Finish(tt.outcome, tt.code, now)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err != nil && c.Status != Running {
				t.Fatal("failed outcome mutated check")
			}
			if tt.outcome == Error && err == nil {
				if err := c.RequirePassed(c.FileID, c.ObjectVersionID); !errors.Is(err, domain.ErrChecksIncomplete) {
					t.Fatal("scanner failure was accepted as passed")
				}
			}
		})
	}
}
