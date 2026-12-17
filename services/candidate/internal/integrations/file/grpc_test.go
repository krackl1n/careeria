package file

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type versionsStub struct{ version *resumeversion.Version }

func (s versionsStub) Get(context.Context, uuid.UUID) (*resumeversion.Version, error) {
	return s.version, nil
}
func (s versionsStub) GetByOperation(_ context.Context, id uuid.UUID) (*resumeversion.Version, error) {
	if id != s.version.OperationID {
		return nil, fmt.Errorf("operation not found")
	}
	return s.version, nil
}

type resumesStub struct{ resume *resume.Resume }

func (s resumesStub) Get(context.Context, uuid.UUID) (*resume.Resume, error) { return s.resume, nil }

func TestGRPCObservation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		change    func(*pb.FileUploadObservation)
		wantError bool
	}{
		{name: "verified ready file"},
		{name: "wrong session file", change: func(u *pb.FileUploadObservation) { u.Session.FileId = uuid.NewString() }, wantError: true},
		{name: "wrong resource", change: func(u *pb.FileUploadObservation) { u.Binding.ResourceId = uuid.NewString() }, wantError: true},
		{name: "wrong owner service", change: func(u *pb.FileUploadObservation) { u.Binding.OwnerService = "communication" }, wantError: true},
		{name: "unknown file status", change: func(u *pb.FileUploadObservation) { u.File.State = pb.FileState_FILE_STATE_UNSPECIFIED }, wantError: true},
		{name: "wrong operation", change: func(u *pb.FileUploadObservation) { u.Session.BeginOperationId = uuid.NewString() }, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			version := &resumeversion.Version{ID: uuid.New(), ResumeID: uuid.New(), OperationID: uuid.New()}
			document := &resume.Resume{ID: version.ResumeID, CandidateID: uuid.New()}
			fileID := uuid.NewString()
			owner := uuid.NewString()
			upload := &pb.FileUploadObservation{File: &pb.StoredFile{Id: fileID, OwnerIdentityId: owner, Purpose: "candidate_resume", State: pb.FileState_FILE_STATE_READY, Verified: &pb.VerifiedFileContent{MimeType: "application/pdf", SizeBytes: 42, Sha256: strings.Repeat("a", 64)}}, Session: &pb.FileUploadSession{FileId: fileID, BeginOperationId: version.OperationID.String()}, Binding: &pb.FileResourceBinding{FileId: fileID, OwnerService: "candidate", ResourceType: "resume_version", ResourceId: version.ID.String(), Status: pb.FileBindingStatus_FILE_BINDING_STATUS_ACTIVE}}
			if tc.change != nil {
				tc.change(upload)
			}
			provider := GRPCProvider{versions: versionsStub{version}, resumes: resumesStub{document}}
			result, err := provider.Observation(t.Context(), upload)
			if (err != nil) != tc.wantError {
				t.Fatalf("observation: %v", err)
			}
			if err != nil {
				return
			}
			if result.CandidateID != document.CandidateID || result.ResumeVersionID != version.ID || result.IdentityID.String() != owner || !result.BindingVerified || result.Metadata == nil || result.Status != resumeversion.Ready {
				t.Fatal("verified binding metadata was lost")
			}
		})
	}
}
