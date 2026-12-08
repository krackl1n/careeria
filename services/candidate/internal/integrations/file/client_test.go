package file

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type providerStub struct {
	Provider
	begin    func(UploadRequest) (resumefile.UploadResult, error)
	complete func() (resumefile.Observation, error)
	download func(DownloadRequest) (resumefile.Download, error)
}

func (p providerStub) Begin(_ context.Context, in UploadRequest) (resumefile.UploadResult, error) {
	return p.begin(in)
}

func (p providerStub) Complete(context.Context, uuid.UUID) (resumefile.Observation, error) {
	return p.complete()
}

func (p providerStub) Download(_ context.Context, in DownloadRequest) (resumefile.Download, error) {
	return p.download(in)
}

func testConfig() Config {
	return Config{
		ResumeMaxBytes:   1000,
		ResumeMediaTypes: []string{"application/pdf"},
		DownloadTTL:      time.Minute,
	}
}

func TestClientComplete(t *testing.T) {
	for _, tt := range []struct {
		name        string
		observation resumefile.Observation
		source      error
		status      resumeversion.Status
		wantError   bool
	}{
		{
			name: "valid file",
			observation: resumefile.Observation{
				Status:          resumeversion.Ready,
				BindingVerified: true,
				Metadata: &resumeversion.Metadata{
					MIMEType:  "application/pdf",
					SizeBytes: 1000,
					Checksum:  "verified",
				},
			},
			status: resumeversion.Ready,
		},
		{
			name: "oversized file",
			observation: resumefile.Observation{
				Status:          resumeversion.Ready,
				BindingVerified: true,
				Metadata: &resumeversion.Metadata{
					MIMEType:  "application/pdf",
					SizeBytes: 1001,
					Checksum:  "verified",
				},
			},
			status: resumeversion.Rejected,
		},
		{
			name: "unexpected media type",
			observation: resumefile.Observation{
				Status:          resumeversion.Ready,
				BindingVerified: true,
				Metadata: &resumeversion.Metadata{
					MIMEType:  "text/html",
					SizeBytes: 100,
					Checksum:  "verified",
				},
			},
			status: resumeversion.Rejected,
		},
		{
			name: "unverified binding",
			observation: resumefile.Observation{
				Status: resumeversion.Ready,
				Metadata: &resumeversion.Metadata{
					MIMEType:  "application/pdf",
					SizeBytes: 100,
					Checksum:  "verified",
				},
			},
			wantError: true,
		},
		{
			name: "missing metadata",
			observation: resumefile.Observation{
				Status:          resumeversion.Ready,
				BindingVerified: true,
			},
			wantError: true,
		},
		{
			name:      "provider failed",
			source:    errors.New("private provider details"),
			wantError: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, err := New(providerStub{complete: func() (resumefile.Observation, error) { return tt.observation, tt.source }}, testConfig(), fixedClock{time.Now()})
			if err != nil {
				t.Fatal(err)
			}
			result, err := client.Complete(context.Background(), uuid.New())
			if tt.wantError {
				if !errors.Is(err, domain.ErrDependency) {
					t.Fatalf("unexpected integration failure: %v", err)
				}
				if strings.Contains(err.Error(), "private provider details") {
					t.Fatal("provider details escaped adapter")
				}
				return
			}
			if err != nil || result.Status != tt.status {
				t.Fatalf("unexpected observation: %+v, %v", result, err)
			}
			if tt.status == resumeversion.Rejected && result.Metadata != nil {
				t.Fatal("rejected metadata remained verified")
			}
		})
	}
}

func TestClientBegin(t *testing.T) {
	now := time.Now().UTC()
	for _, tt := range []struct {
		name   string
		method string
		url    string
		valid  bool
	}{
		{"valid upload", "PUT", "https://files.example/upload", true},
		{"invalid method", "GET", "https://files.example/upload", false},
		{"invalid scheme", "PUT", "javascript:alert(1)", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, err := New(providerStub{begin: func(in UploadRequest) (resumefile.UploadResult, error) {
				if in.MaxBytes != 1000 || len(in.AllowedMIMETypes) != 1 || in.AllowedMIMETypes[0] != "application/pdf" {
					t.Fatal("configured upload constraints were not forwarded")
				}
				in.AllowedMIMETypes[0] = "changed"
				return resumefile.UploadResult{Upload: &resumefile.UploadInstructions{
					URL:       tt.url,
					Method:    tt.method,
					ExpiresAt: now.Add(time.Minute),
				}}, nil
			}}, testConfig(), fixedClock{now})
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				_, err = client.Begin(context.Background(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), "resume.pdf")
				if (err == nil) != tt.valid {
					t.Fatalf("unexpected upload validation: %v", err)
				}
			}
		})
	}
}

func TestClientDownload(t *testing.T) {
	now := time.Now().UTC()
	for _, tt := range []struct {
		name    string
		url     string
		expires time.Time
		valid   bool
	}{
		{"valid URL", "https://files.example/resume", now.Add(time.Minute), true},
		{"expired URL", "https://files.example/resume", now, false},
		{"excessive lifetime", "https://files.example/resume", now.Add(2 * time.Minute), false},
		{"URL credentials", "https://user:password@files.example/resume", now.Add(time.Minute), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, err := New(providerStub{download: func(in DownloadRequest) (resumefile.Download, error) {
				if in.TTL != time.Minute {
					t.Fatal("configured lifetime was not forwarded")
				}
				return resumefile.Download{
					URL:       tt.url,
					ExpiresAt: tt.expires,
				}, nil
			}}, testConfig(), fixedClock{now})
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.Download(context.Background(), uuid.New(), uuid.New(), uuid.New(), uuid.New())
			if (err == nil) != tt.valid {
				t.Fatalf("unexpected URL validation: %v", err)
			}
		})
	}
}
