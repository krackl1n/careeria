package converter

import (
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
)

func TestToBeginUploadInput(t *testing.T) {
	id := uuid.NewString()
	for _, tc := range []struct {
		name    string
		request *pb.BeginUploadRequest
		code    codes.Code
	}{
		{"missing", nil, codes.InvalidArgument},
		{"invalid UUID", &pb.BeginUploadRequest{OperationId: "bad"}, codes.InvalidArgument},
		{"zero UUID", &pb.BeginUploadRequest{OperationId: uuid.Nil.String()}, codes.InvalidArgument},
		{
			"absent declaration",
			&pb.BeginUploadRequest{
				OperationId:      id,
				OwnerIdentityId:  id,
				Purpose:          "resume",
				DeclaredFilename: "resume.pdf",
				ResourceType:     "resume_version",
				ResourceId:       id,
			},
			codes.OK,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ToBeginUploadInput(tc.request)
			if status.Code(err) != tc.code {
				t.Fatalf("error = %v", err)
			}
			if err != nil {
				return
			}
			if got.Declared.SizeBytes != nil || got.Declared.MIMEType != "" || got.Declared.SHA256 != "" {
				t.Fatal("absent declaration was materialized")
			}
		})
	}
}

func TestNilRequests(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"GetUpload", func() error { _, err := ToGetUploadInput(nil); return err }},
		{"GetUploadOperation", func() error { _, err := ToGetUploadOperationInput(nil); return err }},
		{"RenewUploadURL", func() error { _, err := ToRenewUploadURLInput(nil); return err }},
		{"CompleteUpload", func() error { _, err := ToCompleteUploadInput(nil); return err }},
		{"CancelUpload", func() error { _, err := ToCancelUploadInput(nil); return err }},
		{"GetFileStatus", func() error { _, err := ToGetFileStatusInput(nil); return err }},
		{"BindFile", func() error { _, err := ToBindFileInput(nil); return err }},
		{"ReleaseBinding", func() error { _, err := ToReleaseBindingInput(nil); return err }},
		{"GetDownloadURL", func() error { _, err := ToGetDownloadURLInput(nil); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); status.Code(err) != codes.InvalidArgument {
				t.Fatal(err)
			}
		})
	}
}
