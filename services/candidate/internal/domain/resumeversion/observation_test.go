package resumeversion

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func TestObserveFile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   Status
		metadata *Metadata
		want     Status
		wantErr  error
	}{
		{
			name:   "uploading",
			status: Uploading,
			want:   Uploading,
		},
		{
			name:   "checking",
			status: Checking,
			want:   Checking,
		},
		{
			name:   "ready",
			status: Ready,
			metadata: &Metadata{
				MIMEType:  "application/pdf",
				SizeBytes: 12,
				Checksum:  "sha256",
			},
			want: Ready,
		},
		{
			name:   "rejected",
			status: Rejected,
			want:   Rejected,
		},
		{
			name:   "expired",
			status: Expired,
			want:   Expired,
		},
		{
			name:    "ready without metadata is atomic",
			status:  Ready,
			want:    Uploading,
			wantErr: domain.ErrDependency,
		},
		{
			name:    "unknown status is atomic",
			status:  Status("OTHER"),
			want:    Uploading,
			wantErr: domain.ErrDependency,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			v, err := New(uuid.New(), uuid.New(), uuid.New(), 1, "hash", "cv.pdf", now)
			if err != nil {
				t.Fatal(err)
			}
			before := *v
			err = v.ObserveFile(Observation{
				FileID:   uuid.New(),
				Status:   tc.status,
				Metadata: tc.metadata,
			}, now.Add(time.Second))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error=%v, want %v", err, tc.wantErr)
			}
			if v.Status != tc.want {
				t.Fatalf("status=%s, want %s", v.Status, tc.want)
			}
			if tc.wantErr != nil && !reflect.DeepEqual(before, *v) {
				t.Fatal("failed transition changed aggregate")
			}
			if tc.wantErr == nil && (v.FileID == nil || v.Version <= before.Version) {
				t.Fatal("successful observation did not advance file binding")
			}
		})
	}
}

func TestVerifyObservation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		change  func(*Observation)
		wantErr error
	}{
		{name: "verified ready"},
		{
			name:    "foreign identity",
			change:  func(o *Observation) { o.IdentityID = uuid.New() },
			wantErr: domain.ErrDependency,
		},
		{
			name:    "foreign operation",
			change:  func(o *Observation) { o.OperationID = uuid.New() },
			wantErr: domain.ErrDependency,
		},
		{
			name:    "unverified metadata",
			change:  func(o *Observation) { o.BindingVerified = false },
			wantErr: domain.ErrDependency,
		},
		{
			name:    "invalid metadata",
			change:  func(o *Observation) { o.Metadata = &Metadata{} },
			wantErr: domain.ErrDependency,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			identity, candidate := uuid.New(), uuid.New()
			v, err := New(uuid.New(), uuid.New(), uuid.New(), 1, "hash", "cv.pdf", time.Now())
			if err != nil {
				t.Fatal(err)
			}
			o := Observation{
				Resolved:        true,
				Exists:          true,
				BindingVerified: true,
				IdentityID:      identity,
				CandidateID:     candidate,
				OperationID:     v.OperationID,
				ResumeVersionID: v.ID,
				FileID:          uuid.New(),
				Purpose:         "candidate_resume",
				Status:          Ready,
				Metadata: &Metadata{
					MIMEType:  "application/pdf",
					SizeBytes: 12,
					Checksum:  "sha256",
				},
			}
			if tc.change != nil {
				tc.change(&o)
			}
			if err := v.VerifyObservation(o, identity, candidate); !errors.Is(err, tc.wantErr) {
				t.Fatalf("error=%v, want %v", err, tc.wantErr)
			}
		})
	}
}
