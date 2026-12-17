package verification

import (
	"errors"
	"math"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

func TestRequestNextOrdinal(t *testing.T) {
	for _, tc := range []struct {
		name    string
		request *Request
		want    int64
		err     error
	}{
		{name: "first submission", want: 1},
		{name: "after rejection", request: &Request{Ordinal: 3, Status: Rejected}, want: 4},
		{
			name:    "pending blocks another",
			request: &Request{Ordinal: 3, Status: Pending},
			err:     domain.ErrState,
		},
		{
			name:    "ordinal overflow",
			request: &Request{Ordinal: math.MaxInt64, Status: Rejected},
			err:     domain.ErrInvalid,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.request.NextOrdinal()
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("got %d %v, want %d %v", got, err, tc.want, tc.err)
			}
		})
	}
}

func TestDecisionApply(t *testing.T) {
	for _, tc := range []struct {
		name     string
		decision Decision
		status   Status
		want     error
	}{
		{name: "approve", decision: Approve, status: Approved},
		{name: "reject", decision: Reject, status: Rejected},
		{name: "unknown decision", decision: "OTHER", want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request, current := verification(t)
			err := tc.decision.Apply(request, uuid.New(), "review", current, request.Ordinal, request.SubmittedAt)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil && request.Status != tc.status {
				t.Fatalf("status=%s", request.Status)
			}
		})
	}
}
