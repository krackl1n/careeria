package file

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type providerStub struct {
	Provider
	begin    func(UploadRequest) (resumefile.UploadResult, error)
	complete func(uuid.UUID) (resumefile.Observation, error)
	lookup   func(uuid.UUID) (resumefile.Observation, error)
	release  func(ReleaseRequest) error
	download func(DownloadRequest) (resumefile.Download, error)
}

func (p providerStub) Begin(_ context.Context, in UploadRequest) (resumefile.UploadResult, error) {
	return p.begin(in)
}

func (p providerStub) Complete(_ context.Context, id uuid.UUID) (resumefile.Observation, error) {
	return p.complete(id)
}

func (p providerStub) Lookup(_ context.Context, id uuid.UUID) (resumefile.Observation, error) {
	return p.lookup(id)
}

func (p providerStub) Release(_ context.Context, in ReleaseRequest) error { return p.release(in) }
func (p providerStub) Download(_ context.Context, in DownloadRequest) (resumefile.Download, error) {
	return p.download(in)
}

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name     string
		provider Provider
		want     error
	}{
		{
			"provider",
			providerStub{},
			nil,
		},
		{
			"missing provider",
			nil,
			domain.ErrInvalid,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := New(tc.provider)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if tc.want == nil && client == nil {
				t.Fatal("client is missing")
			}
		})
	}
}

func TestClientBegin(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source error
	}{
		{
			"success",
			nil,
		},
		{
			"provider failure",
			errors.New("private provider details"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			operation, actor, candidate, version, fileID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
			_ = operation
			_ = actor
			_ = candidate
			_ = version
			_ = fileID
			want := resumefile.UploadResult{
				Observation: resumefile.Observation{OperationID: operation},
				Upload: &resumefile.UploadInstructions{
					URL:       "https://files.example/upload",
					Method:    "PUT",
					ExpiresAt: time.Now().Add(time.Minute),
				},
			}
			client, err := New(providerStub{begin: func(in UploadRequest) (resumefile.UploadResult, error) {
				if in.OperationID != operation || in.IdentityID != actor || in.CandidateID != candidate || in.ResumeVersionID != version || in.Purpose != resumefile.Purpose || in.OriginalFilename != "cv.pdf" {
					t.Fatal("upload binding lost")
				}
				return want, tc.source
			}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Begin(context.Background(), operation, actor, candidate, version, "cv.pdf")
			if tc.source != nil {
				if !errors.Is(err, domain.ErrDependency) {
					t.Fatalf("unclassified provider error: %v", err)
				}
				if strings.Contains(err.Error(), "private provider details") {
					t.Fatal("provider details escaped adapter")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response changed: %+v", got)
			}
		})
	}
}

func TestClientComplete(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source error
	}{
		{
			"success",
			nil,
		},
		{
			"provider failure",
			errors.New("private provider details"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			operation, actor, candidate, version, fileID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
			_ = operation
			_ = actor
			_ = candidate
			_ = version
			_ = fileID
			want := resumefile.Observation{
				OperationID: operation,
				FileID:      fileID,
				Status:      resumeversion.Checking,
			}
			client, err := New(providerStub{complete: func(id uuid.UUID) (resumefile.Observation, error) {
				if id != operation {
					t.Fatal("operation ID lost")
				}
				return want, tc.source
			}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Complete(context.Background(), operation)
			if tc.source != nil {
				if !errors.Is(err, domain.ErrDependency) {
					t.Fatalf("unclassified provider error: %v", err)
				}
				if strings.Contains(err.Error(), "private provider details") {
					t.Fatal("provider details escaped adapter")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response changed: %+v", got)
			}
		})
	}
}

func TestClientLookup(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source error
	}{
		{
			"success",
			nil,
		},
		{
			"provider failure",
			errors.New("private provider details"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			operation, actor, candidate, version, fileID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
			_ = operation
			_ = actor
			_ = candidate
			_ = version
			_ = fileID
			want := resumefile.Observation{
				OperationID: operation,
				FileID:      fileID,
				Status:      resumeversion.Checking,
			}
			client, err := New(providerStub{lookup: func(id uuid.UUID) (resumefile.Observation, error) {
				if id != operation {
					t.Fatal("operation ID lost")
				}
				return want, tc.source
			}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Lookup(context.Background(), operation)
			if tc.source != nil {
				if !errors.Is(err, domain.ErrDependency) {
					t.Fatalf("unclassified provider error: %v", err)
				}
				if strings.Contains(err.Error(), "private provider details") {
					t.Fatal("provider details escaped adapter")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response changed: %+v", got)
			}
		})
	}
}

func TestClientRelease(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source error
	}{
		{
			"success",
			nil,
		},
		{
			"provider failure",
			errors.New("private provider details"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			operation, actor, candidate, version, fileID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
			_ = operation
			_ = actor
			_ = candidate
			_ = version
			_ = fileID
			client, err := New(providerStub{release: func(in ReleaseRequest) error {
				if in.OperationID != operation || in.UploadOperationID != actor || in.CandidateID != candidate || in.ResumeVersionID != version || in.FileID == nil || *in.FileID != fileID || in.Purpose != resumefile.Purpose {
					t.Fatal("release binding lost")
				}
				return tc.source
			}})
			if err != nil {
				t.Fatal(err)
			}
			err = client.Release(context.Background(), operation, actor, candidate, version, fileID)
			if tc.source != nil {
				if !errors.Is(err, domain.ErrDependency) {
					t.Fatalf("unclassified provider error: %v", err)
				}
				if strings.Contains(err.Error(), "private provider details") {
					t.Fatal("provider details escaped adapter")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestClientDownload(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source error
	}{
		{
			"success",
			nil,
		},
		{
			"provider failure",
			errors.New("private provider details"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			operation, actor, candidate, version, fileID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
			_ = operation
			_ = actor
			_ = candidate
			_ = version
			_ = fileID
			want := resumefile.Download{
				URL:       "https://files.example/download",
				ExpiresAt: time.Now().Add(time.Minute),
			}
			client, err := New(providerStub{download: func(in DownloadRequest) (resumefile.Download, error) {
				if in.ActorID != actor || in.CandidateID != candidate || in.ResumeVersionID != version || in.FileID != fileID || in.Purpose != resumefile.Purpose {
					t.Fatal("download binding lost")
				}
				return want, tc.source
			}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Download(context.Background(), actor, candidate, version, fileID)
			if tc.source != nil {
				if !errors.Is(err, domain.ErrDependency) {
					t.Fatalf("unclassified provider error: %v", err)
				}
				if strings.Contains(err.Error(), "private provider details") {
					t.Fatal("provider details escaped adapter")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response changed: %+v", got)
			}
		})
	}
}
