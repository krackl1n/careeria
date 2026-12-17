package openapi

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"strings"
	"testing"
)

func TestFileUploadInputValidation(t *testing.T) {
	id := "e16fbd01-c912-42b0-9a7a-f57acf31e334"
	valid := &pb.BeginUploadRequest{OperationId: id, OwnerIdentityId: id, Purpose: "candidate_resume", DeclaredFilename: "resume.pdf", ResourceType: "resume_version", ResourceId: id}
	for _, tt := range []struct {
		name    string
		change  func(*pb.BeginUploadRequest)
		invalid bool
	}{
		{name: "valid"},
		{name: "unicode filename", change: func(r *pb.BeginUploadRequest) { r.DeclaredFilename = "Резюме.pdf" }},
		{name: "missing owner", change: func(r *pb.BeginUploadRequest) { r.OwnerIdentityId = "" }, invalid: true},
		{name: "invalid operation", change: func(r *pb.BeginUploadRequest) { r.OperationId = "invalid" }, invalid: true},
		{name: "empty filename", change: func(r *pb.BeginUploadRequest) { r.DeclaredFilename = "" }, invalid: true},
		{name: "filename header injection", change: func(r *pb.BeginUploadRequest) { r.DeclaredFilename = "a\r\n.pdf" }, invalid: true},
		{name: "invalid purpose", change: func(r *pb.BeginUploadRequest) { r.Purpose = "invalid purpose" }, invalid: true},
		{name: "missing resource", change: func(r *pb.BeginUploadRequest) { r.ResourceId = "" }, invalid: true},
		{name: "declared size", change: func(r *pb.BeginUploadRequest) { r.DeclaredSizeBytes = proto.Int64(1) }},
		{name: "declared zero size", change: func(r *pb.BeginUploadRequest) { r.DeclaredSizeBytes = proto.Int64(0) }, invalid: true},
		{name: "valid MIME", change: func(r *pb.BeginUploadRequest) { r.DeclaredMimeType = proto.String("application/pdf") }},
		{name: "invalid MIME", change: func(r *pb.BeginUploadRequest) { r.DeclaredMimeType = proto.String("application /pdf") }, invalid: true},
		{name: "declared digest", change: func(r *pb.BeginUploadRequest) { r.DeclaredSha256 = proto.String(strings.Repeat("a", 64)) }},
		{name: "invalid digest", change: func(r *pb.BeginUploadRequest) { r.DeclaredSha256 = proto.String("etag-is-not-sha256") }, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := proto.Clone(valid).(*pb.BeginUploadRequest)
			if tt.change != nil {
				tt.change(request)
			}
			if err := request.ValidateAll(); (err != nil) != tt.invalid {
				t.Fatalf("unexpected result %v", err)
			}
		})
	}
}
func TestFileMutationVersions(t *testing.T) {
	id := "e16fbd01-c912-42b0-9a7a-f57acf31e334"
	for _, tt := range []struct {
		name    string
		request interface{ ValidateAll() error }
		invalid bool
	}{
		{"renew", &pb.RenewUploadURLRequest{UploadSessionId: id, PartNumber: 1, ExpectedSessionVersion: 1, ExpectedFileVersion: 1}, false},
		{"missing part", &pb.RenewUploadURLRequest{UploadSessionId: id, ExpectedSessionVersion: 1, ExpectedFileVersion: 1}, true},
		{"missing upload version", &pb.CompleteUploadRequest{UploadSessionId: id, ExpectedFileVersion: 1}, true},
		{"missing file guard", &pb.CompleteUploadRequest{UploadSessionId: id, ExpectedSessionVersion: 1}, true},
		{"complete", &pb.CompleteUploadRequest{UploadSessionId: id, ExpectedFileVersion: 1, ExpectedSessionVersion: 1}, false},
		{"cancel", &pb.CancelUploadRequest{UploadSessionId: id, ExpectedFileVersion: 1, ExpectedSessionVersion: 1}, false},
		{"bind", &pb.BindFileRequest{FileId: id, OperationId: id, ResourceId: id, ResourceType: "application", ExpectedFileVersion: 1}, false},
		{"release", &pb.ReleaseBindingRequest{FileId: id, BindingId: id, OperationId: id, ExpectedFileVersion: 1, ExpectedBindingVersion: 1}, false},
		{"missing binding guard", &pb.ReleaseBindingRequest{FileId: id, BindingId: id, OperationId: id, ExpectedFileVersion: 1}, true},
		{"download", &pb.GetDownloadURLRequest{FileId: id, BindingId: id}, false},
		{"unscoped download", &pb.GetDownloadURLRequest{FileId: id}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.request.ValidateAll(); (err != nil) != tt.invalid {
				t.Fatalf("unexpected result %v", err)
			}
		})
	}
}
func TestFilePublicModelsHideStorage(t *testing.T) {
	for _, file := range []protoreflect.FileDescriptor{pb.File_careeria_file_v1_file_proto, pb.File_careeria_file_v1_file_upload_service_proto, pb.File_careeria_file_v1_file_binding_service_proto} {
		t.Run(string(file.Path()), func(t *testing.T) {
			for i := 0; i < file.Messages().Len(); i++ {
				message := file.Messages().Get(i)
				for j := 0; j < message.Fields().Len(); j++ {
					name := string(message.Fields().Get(j).Name())
					switch name {
					case "storage_object_key", "storage_version_id", "multipart_upload_id", "request_hash", "caller_service":
						t.Errorf("internal field leaked into public contract: %s.%s", message.FullName(), name)
					}
				}
			}
		})
	}
}
