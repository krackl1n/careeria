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

func TestListDiscoverableCandidates(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied int
		limit  int
		want   []int
		next   int
		checks int
	}{
		{
			"skip first denied",
			0,
			1,
			[]int{1},
			1,
			3,
		},
		{
			"stop at first allowed",
			1,
			1,
			[]int{0},
			0,
			2,
		},
		{
			"whole page",
			-1,
			3,
			[]int{
				0,
				1,
				2,
			},
			-1,
			4,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			ids := []uuid.UUID{
				uuid.New(),
				uuid.New(),
				uuid.New(),
			}
			auth := &permissions{denied: uuid.New()}
			if tc.denied >= 0 {
				auth.denied = ids[tc.denied]
			}
			cards := make([]view.Card, 3)
			for i, id := range ids {
				cards[i] = view.Card{
					CandidateID: id,
					CreatedAt:   now,
				}
			}
			s := &Service{deps: Dependencies{
				Transactions: directTransactions{},
				Reader:       pageReader{page: view.Page{Candidates: cards}},
				Access:       candidatevisibility.Visibility{Authorizer: auth},
			}}
			page, err := s.ListDiscoverableCandidates(context.Background(), uuid.New(), tc.limit, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Candidates) != len(tc.want) {
				t.Fatal("wrong visible page size")
			}
			for i, index := range tc.want {
				if page.Candidates[i].CandidateID != ids[index] {
					t.Fatal("wrong visible row")
				}
			}
			if tc.next < 0 {
				if page.Next != nil {
					t.Fatal("unexpected cursor")
				}
			} else if page.Next == nil || page.Next.ID != ids[tc.next] || page.Next.CreatedAt != now {
				t.Fatal("cursor does not point to last examined row")
			}
			if auth.checks != tc.checks {
				t.Fatalf("checks=%d, want %d", auth.checks, tc.checks)
			}
		})
	}
}

type directTransactions struct{}

func (directTransactions) Do(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
