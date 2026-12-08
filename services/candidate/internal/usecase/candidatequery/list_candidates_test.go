package candidatequery

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/service/candidatevisibility"
)

type pageReader struct {
	ProfileReader
	page view.Page
}

func (r pageReader) ScanDiscoverable(context.Context, int, *view.Cursor) (view.Page, error) {
	return r.page, nil
}

type permissions struct {
	denied uuid.UUID
	checks int
}

func (a *permissions) Check(_ context.Context, _ uuid.UUID, candidateID uuid.UUID, _ uuid.UUID, _ profile.Permission) (bool, error) {
	a.checks++
	return candidateID != a.denied, nil
}

func TestFilteredPageContinuesAfterLastExaminedCandidate(t *testing.T) {
	now := time.Now()
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	auth := &permissions{denied: a}
	s := &Service{deps: Dependencies{
		Transactions: directTransactions{},
		Reader: pageReader{page: view.Page{Candidates: []view.Card{{
			CandidateID: a,
			CreatedAt:   now,
		}, {
			CandidateID: b,
			CreatedAt:   now,
		}, {
			CandidateID: c,
			CreatedAt:   now,
		}}}},
		Access: candidatevisibility.Visibility{Authorizer: auth},
	}}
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

type directTransactions struct{}

func (directTransactions) Do(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
