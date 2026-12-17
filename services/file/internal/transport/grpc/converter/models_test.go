package converter

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
)

func TestFile(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name  string
		value *file.File
		code  codes.Code
	}{
		{"missing", nil, codes.Internal},
		{"unknown state", &file.File{State: "invalid"}, codes.Internal},
		{"missing timestamps", &file.File{State: file.Uploading}, codes.Internal},
		{"invalid timestamp", &file.File{State: file.Uploading, CreatedAt: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}, codes.Internal},
		{
			"optional metadata",
			&file.File{
				ID:               uuid.New(),
				OwnerIdentityID:  uuid.New(),
				State:            file.Uploading,
				CreatedAt:        now,
				UpdatedAt:        now,
				StorageObjectKey: "private-key",
				StorageVersionID: "private-version",
			},
			codes.OK,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := File(tc.value)
			if status.Code(err) != tc.code {
				t.Fatalf("error = %v", err)
			}
			if err != nil {
				return
			}
			if got.Verified != nil || got.ReadyAt != nil || got.DeletedAt != nil {
				t.Fatal("absent optional fields were materialized")
			}
			raw, err := protojson.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(raw), "private-") {
				t.Fatal("private storage metadata leaked")
			}
		})
	}
}

func TestSession(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name  string
		value *uploadsession.Session
		code  codes.Code
	}{
		{"missing", nil, codes.Internal},
		{"unknown state", &uploadsession.Session{State: "invalid"}, codes.Internal},
		{
			"absent last grant",
			&uploadsession.Session{
				ID:                uuid.New(),
				FileID:            uuid.New(),
				BeginOperationID:  uuid.New(),
				State:             uploadsession.Initializing,
				CreatedAt:         now,
				UpdatedAt:         now,
				ExpiresAt:         now.Add(time.Hour),
				RequestHash:       "private-hash",
				MultipartUploadID: "private-multipart",
			},
			codes.OK,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Session(tc.value)
			if status.Code(err) != tc.code {
				t.Fatalf("error = %v", err)
			}
			if err != nil {
				return
			}
			if got.LastUploadUrlExpiresAt != nil {
				t.Fatal("missing last grant was materialized")
			}
			raw, err := protojson.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(raw), "private-") {
				t.Fatal("private session metadata leaked")
			}
		})
	}
}

func TestBinding(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name     string
		released bool
		missing  bool
	}{{name: "pending"}, {name: "released", released: true}, {name: "missing", missing: true}} {
		t.Run(tc.name, func(t *testing.T) {
			b := &binding.Binding{
				ID:              uuid.New(),
				FileID:          uuid.New(),
				OwnerService:    "candidate",
				ResourceType:    "resume_version",
				ResourceID:      uuid.New(),
				BindOperationID: uuid.New(),
				Status:          binding.Pending,
				CreatedAt:       now,
			}
			if tc.released {
				b.Status = binding.Released
				b.ReleaseOperationID = uuid.New()
				b.ReleasedAt = now
			}
			if tc.missing {
				b = nil
			}
			got, err := Binding(b)
			if tc.missing {
				if status.Code(err) != codes.Internal {
					t.Fatal(err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.released {
				if got.ReleaseOperationId == nil || *got.ReleaseOperationId != b.ReleaseOperationID.String() || got.ReleasedAt == nil {
					t.Fatal("released fields were lost")
				}
			} else if got.ReleaseOperationId != nil || got.ReleasedAt != nil {
				t.Fatal("absent release fields were materialized")
			}
		})
	}
}

func TestUploadPart(t *testing.T) {
	for _, tc := range []struct {
		name   string
		url    string
		part   int32
		expiry time.Time
		code   codes.Code
	}{
		{"valid", "https://objects.example/part?signature=value", 3, time.Now().UTC(), codes.OK},
		{"invalid URL", "file:///private", 1, time.Now().UTC(), codes.Internal},
		{"invalid part", "https://objects.example/part", 0, time.Now().UTC(), codes.Internal},
		{"missing expiry", "https://objects.example/part", 1, time.Time{}, codes.Internal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := UploadPart(storage.SignedURL{URL: tc.url, ExpiresAt: tc.expiry}, tc.part)
			if status.Code(err) != tc.code {
				t.Fatalf("error = %v", err)
			}
			if err != nil {
				return
			}
			if got.PartNumber != tc.part || got.Method != "PUT" || got.Url != tc.url || !got.ExpiresAt.AsTime().Equal(tc.expiry) {
				t.Fatal(got)
			}
		})
	}
}

func TestFileState(t *testing.T) {
	for _, tc := range []struct {
		value   file.State
		want    pb.FileState
		invalid bool
	}{
		{file.Uploading, pb.FileState_FILE_STATE_UPLOADING, false}, {file.Checking, pb.FileState_FILE_STATE_CHECKING, false},
		{file.Ready, pb.FileState_FILE_STATE_READY, false}, {file.Rejected, pb.FileState_FILE_STATE_REJECTED, false},
		{file.Deleting, pb.FileState_FILE_STATE_DELETING, false}, {file.Deleted, pb.FileState_FILE_STATE_DELETED, false},
		{"future", 0, true},
	} {
		t.Run(string(tc.value), func(t *testing.T) {
			got, err := FileState(tc.value)
			if (err != nil) != tc.invalid || got != tc.want {
				t.Fatal(got, err)
			}
		})
	}
}

func TestUploadState(t *testing.T) {
	for _, tc := range []struct {
		value   uploadsession.State
		want    pb.FileUploadState
		invalid bool
	}{
		{uploadsession.Initializing, pb.FileUploadState_FILE_UPLOAD_STATE_INITIALIZING, false}, {uploadsession.Uploading, pb.FileUploadState_FILE_UPLOAD_STATE_UPLOADING, false},
		{uploadsession.Completing, pb.FileUploadState_FILE_UPLOAD_STATE_COMPLETING, false}, {uploadsession.Completed, pb.FileUploadState_FILE_UPLOAD_STATE_COMPLETED, false},
		{uploadsession.Cancelled, pb.FileUploadState_FILE_UPLOAD_STATE_CANCELLED, false}, {uploadsession.Expired, pb.FileUploadState_FILE_UPLOAD_STATE_EXPIRED, false},
		{"future", 0, true},
	} {
		t.Run(string(tc.value), func(t *testing.T) {
			got, err := UploadState(tc.value)
			if (err != nil) != tc.invalid || got != tc.want {
				t.Fatal(got, err)
			}
		})
	}
}

func TestBindingStatus(t *testing.T) {
	for _, tc := range []struct {
		value   binding.Status
		want    pb.FileBindingStatus
		invalid bool
	}{
		{binding.Pending, pb.FileBindingStatus_FILE_BINDING_STATUS_PENDING, false}, {binding.Active, pb.FileBindingStatus_FILE_BINDING_STATUS_ACTIVE, false},
		{binding.Released, pb.FileBindingStatus_FILE_BINDING_STATUS_RELEASED, false}, {"future", 0, true},
	} {
		t.Run(string(tc.value), func(t *testing.T) {
			got, err := BindingStatus(tc.value)
			if (err != nil) != tc.invalid || got != tc.want {
				t.Fatal(got, err)
			}
		})
	}
}
