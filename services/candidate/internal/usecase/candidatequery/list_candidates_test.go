package candidatequery

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
)

type pageReader struct {
	ports.ProfileReader
	page view.Page
}

func (r pageReader) ScanDiscoverable(context.Context, int, *view.Cursor) (view.Page, error) {
	return r.page, nil
}

type permissions struct {
	denied uuid.UUID
	checks int
}

func (a *permissions) Check(_ context.Context, r access.Request) (bool, error) {
	a.checks++
	return r.CandidateID != a.denied, nil
}
func TestFilteredPageContinuesAfterLastExaminedCandidate(t *testing.T) {
	now := time.Now()
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	auth := &permissions{denied: a}
	s := &Service{deps: Dependencies{Reader: pageReader{page: view.Page{Candidates: []view.Card{{CandidateID: a, CreatedAt: now}, {CandidateID: b, CreatedAt: now}, {CandidateID: c, CreatedAt: now}}}}, Authorizer: auth}}
	page, err := s.ListDiscoverableCandidates(context.Background(), uuid.New(), 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Candidates) != 1 || page.Candidates[0].CandidateID != b || page.Next == nil || page.Next.ID != b || page.Next.CreatedAt != now {
		t.Fatalf("wrong filtered cursor: %+v", page)
	}
	if auth.checks != 3 {
		t.Fatalf("unbounded or skipped checks: %d", auth.checks)
	}
}
