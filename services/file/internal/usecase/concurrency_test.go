package usecase_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
)

func TestBeginUploadConcurrent(t *testing.T) {
	for _, workers := range []int{2, 4} {
		t.Run(strconv.Itoa(workers), func(t *testing.T) {
			w := newWorkflow(t)
			op, owner, target := uuid.New(), uuid.New(), uuid.New()
			results := make([]readmodel.Upload, workers)
			failures := make([]error, workers)
			start := make(chan struct{})
			var group sync.WaitGroup
			for i := range workers {
				group.Go(func() {
					<-start
					results[i], _, failures[i] = w.upload.BeginUpload(t.Context(), w.caller, op, owner, "resume", "resume.pdf", "resume_version", target, content.Declaration{})
				})
			}
			close(start)
			group.Wait()
			for i, result := range results {
				requireError(t, failures[i], nil)
				if result.File.ID != results[0].File.ID || result.Session.ID != results[0].Session.ID || result.Binding.ID != results[0].Binding.ID {
					t.Fatal("concurrent begin duplicated roots")
				}
			}
			var count int
			err := w.d.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT count(*) FROM public.files`).Scan(&count)
			requireError(t, err, nil)
			if count != 1 {
				t.Fatalf("orphan files = %d", count-1)
			}
		})
	}
}

func TestBindFileConcurrent(t *testing.T) {
	for _, sameOperation := range []bool{false, true} {
		t.Run(map[bool]string{false: "two independent operations", true: "same operation replay"}[sameOperation], func(t *testing.T) {
			w := newWorkflow(t)
			u := w.ready(t)
			ops := []uuid.UUID{uuid.New(), uuid.New()}
			targets := []uuid.UUID{uuid.New(), uuid.New()}
			if sameOperation {
				ops[1] = ops[0]
				targets[1] = targets[0]
			}
			failures := make([]error, 2)
			start := make(chan struct{})
			var group sync.WaitGroup
			for i := range 2 {
				group.Go(func() {
					<-start
					_, _, failures[i] = w.binding.BindFile(t.Context(), w.caller, u.File.ID, ops[i], u.File.Version, "application", targets[i])
				})
			}
			close(start)
			group.Wait()
			success, conflict := 0, 0
			for _, err := range failures {
				if err == nil {
					success++
				} else if errors.Is(err, domain.ErrConflict) {
					conflict++
				} else {
					t.Fatal(err)
				}
			}
			if sameOperation {
				if success != 2 {
					t.Fatal(failures)
				}
			} else if success != 1 || conflict != 1 {
				t.Fatal(failures)
			}
			counts, err := w.d.bindings.CountHoldingMany(context.Background(), []uuid.UUID{u.File.ID})
			requireError(t, err, nil)
			if counts[u.File.ID] != 2 {
				t.Fatalf("bindings = %d", counts[u.File.ID])
			}
		})
	}
}
