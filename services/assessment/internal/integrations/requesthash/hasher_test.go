package requesthash_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/requesthash"
)

func TestHashRevision(t *testing.T) {
	actor, template := uuid.New(), uuid.New()
	h := requesthash.Hasher{}
	v1, err := grading.NewStrictAuto("v1")
	if err != nil {
		t.Fatal(err)
	}
	v2, err := grading.NewStrictAuto("v2")
	if err != nil {
		t.Fatal(err)
	}
	original, err := h.HashRevision(actor, template, revision.Configuration{ScoringPolicy: v1})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		config revision.Configuration
		same   bool
	}{
		{name: "same policy", config: revision.Configuration{ScoringPolicy: v1}, same: true},
		{name: "algorithm changed", config: revision.Configuration{ScoringPolicy: v2}},
		{name: "explicit zero threshold", config: revision.Configuration{ScoringPolicy: v1, HasPassingThreshold: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := h.HashRevision(actor, template, tc.config)
			if err != nil {
				t.Fatal(err)
			}
			if (got == original) != tc.same {
				t.Fatalf("same hash=%v, want %v", got == original, tc.same)
			}
		})
	}
}

func TestHashAssignment(t *testing.T) {
	actor, source, candidate, application := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	deadline := time.Unix(90000, 0).UTC()
	h := requesthash.Hasher{}
	original, err := h.HashAssignment(actor, source, candidate, application, nil, deadline)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		reviewers []uuid.UUID
		deadline  time.Time
		same      bool
	}{
		{name: "empty repeated field", reviewers: []uuid.UUID{}, deadline: deadline, same: true},
		{name: "same instant", deadline: deadline.In(time.FixedZone("MSK", 3*3600)), same: true},
		{name: "reviewer added", reviewers: []uuid.UUID{uuid.New()}, deadline: deadline},
		{name: "deadline changed", deadline: deadline.Add(time.Second)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := h.HashAssignment(actor, source, candidate, application, tc.reviewers, tc.deadline)
			if err != nil {
				t.Fatal(err)
			}
			if (got == original) != tc.same {
				t.Fatalf("same hash=%v, want %v", got == original, tc.same)
			}
		})
	}
}
