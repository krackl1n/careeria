package resumeversion

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func versionFixture(t *testing.T, status Status) *Version {
	t.Helper()
	now := time.Now()
	v, err := New(uuid.New(), uuid.New(), uuid.New(), 1, "hash", "cv.pdf", now)
	if err != nil {
		t.Fatal(err)
	}
	if status != Uploading {
		if err := v.BindFile(uuid.New(), now); err != nil {
			t.Fatal(err)
		}
		if err := v.StartChecking(now); err != nil {
			t.Fatal(err)
		}
	}
	if status == Ready {
		if err := v.MarkReady(Metadata{
			MIMEType:  "application/pdf",
			SizeBytes: 10,
			Checksum:  "hash",
		}, now); err != nil {
			t.Fatal(err)
		}
	}
	if status == Cancelled {
		if err := v.Cancel(now); err != nil {
			t.Fatal(err)
		}
	}
	return v
}

func TestCancel(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  Status
		valid   bool
		advance bool
	}{
		{
			"uploading",
			Uploading,
			true,
			true,
		},
		{
			"checking",
			Checking,
			true,
			true,
		},
		{
			"cancelled",
			Cancelled,
			true,
			false,
		},
		{
			"ready",
			Ready,
			false,
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := versionFixture(t, tc.status)
			before := *v
			err := v.Cancel(v.UpdatedAt)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *v) {
				t.Fatal("failed cancellation mutated upload")
			}
			if err == nil && (v.Status != Cancelled || (v.Version > before.Version) != tc.advance) {
				t.Fatal("cancellation state lost")
			}
		})
	}
}

func TestMarkReady(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   Status
		metadata Metadata
		valid    bool
	}{
		{
			"checking",
			Checking,
			Metadata{
				MIMEType:  "application/pdf",
				SizeBytes: 10,
				Checksum:  "hash",
			},
			true,
		},
		{
			"uploading",
			Uploading,
			Metadata{
				MIMEType:  "application/pdf",
				SizeBytes: 10,
				Checksum:  "hash",
			},
			false,
		},
		{
			"cancelled",
			Cancelled,
			Metadata{
				MIMEType:  "application/pdf",
				SizeBytes: 10,
				Checksum:  "hash",
			},
			false,
		},
		{
			"invalid metadata",
			Checking,
			Metadata{},
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := versionFixture(t, tc.status)
			before := *v
			err := v.MarkReady(tc.metadata, v.UpdatedAt)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *v) {
				t.Fatal("failed readiness mutated version")
			}
			if err == nil && (v.Status != Ready || v.Verified == nil || *v.Verified != tc.metadata) {
				t.Fatal("verified metadata lost")
			}
		})
	}
}

func TestBindFile(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status Status
		valid  bool
	}{
		{
			"uploading",
			Uploading,
			true,
		},
		{
			"ready is frozen",
			Ready,
			false,
		},
		{
			"cancelled is terminal",
			Cancelled,
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := versionFixture(t, tc.status)
			before := *v
			fileID := uuid.New()
			err := v.BindFile(fileID, v.UpdatedAt)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil && !reflect.DeepEqual(before, *v) {
				t.Fatal("rejected binding changed metadata")
			}
			if err == nil && (v.FileID == nil || *v.FileID != fileID) {
				t.Fatal("file binding lost")
			}
		})
	}
}
