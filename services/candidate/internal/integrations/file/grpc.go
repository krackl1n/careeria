package file

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Versions interface {
	Get(context.Context, uuid.UUID) (*resumeversion.Version, error)
	GetByOperation(context.Context, uuid.UUID) (*resumeversion.Version, error)
}
type Resumes interface {
	Get(context.Context, uuid.UUID) (*resume.Resume, error)
}
type GRPCProvider struct {
	uploads  pb.FileUploadServiceClient
	bindings pb.FileBindingServiceClient
	versions Versions
	resumes  Resumes
}

func NewGRPCProvider(conn grpc.ClientConnInterface, versions Versions, resumes Resumes) (*GRPCProvider, error) {
	if conn == nil || versions == nil || resumes == nil {
		return nil, fmt.Errorf("File gRPC connection and resume readers are required")
	}
	return &GRPCProvider{uploads: pb.NewFileUploadServiceClient(conn), bindings: pb.NewFileBindingServiceClient(conn), versions: versions, resumes: resumes}, nil
}
func (p *GRPCProvider) Observation(ctx context.Context, u *pb.FileUploadObservation) (resumefile.Observation, error) {
	if u == nil || u.File == nil || u.Session == nil || u.Binding == nil {
		return resumefile.Observation{}, fmt.Errorf("File returned incomplete upload observation")
	}
	op, err := uuid.Parse(u.Session.BeginOperationId)
	if err != nil {
		return resumefile.Observation{}, err
	}
	v, err := p.versions.GetByOperation(ctx, op)
	if err != nil {
		return resumefile.Observation{}, err
	}
	r, err := p.resumes.Get(ctx, v.ResumeID)
	if err != nil {
		return resumefile.Observation{}, err
	}
	id, err := uuid.Parse(u.File.Id)
	if err != nil {
		return resumefile.Observation{}, err
	}
	owner, err := uuid.Parse(u.File.OwnerIdentityId)
	if err != nil {
		return resumefile.Observation{}, err
	}
	if u.Session.FileId != u.File.Id || v.OperationID != op || u.Binding.ResourceId != v.ID.String() || u.Binding.ResourceType != "resume_version" || u.Binding.OwnerService != "candidate" || u.Binding.FileId != u.File.Id || u.File.Purpose != resumefile.Purpose {
		return resumefile.Observation{}, fmt.Errorf("File returned an upload with different scope")
	}
	state := map[pb.FileState]resumeversion.Status{pb.FileState_FILE_STATE_UPLOADING: resumeversion.Uploading, pb.FileState_FILE_STATE_CHECKING: resumeversion.Checking, pb.FileState_FILE_STATE_READY: resumeversion.Ready, pb.FileState_FILE_STATE_REJECTED: resumeversion.Rejected, pb.FileState_FILE_STATE_DELETING: resumeversion.Expired, pb.FileState_FILE_STATE_DELETED: resumeversion.Expired}[u.File.State]
	if state == "" {
		return resumefile.Observation{}, fmt.Errorf("unknown File state")
	}
	result := resumefile.Observation{Resolved: true, Exists: true, BindingVerified: u.Binding.Status == pb.FileBindingStatus_FILE_BINDING_STATUS_ACTIVE, OperationID: op, IdentityID: owner, CandidateID: r.CandidateID, ResumeVersionID: v.ID, FileID: id, Purpose: u.File.Purpose, Status: state}
	if u.File.Verified != nil {
		result.Metadata = &resumeversion.Metadata{MIMEType: u.File.Verified.MimeType, SizeBytes: u.File.Verified.SizeBytes, Checksum: u.File.Verified.Sha256}
	}
	return result, nil
}
func (p *GRPCProvider) Begin(ctx context.Context, in UploadRequest) (resumefile.UploadResult, error) {
	result, err := p.uploads.BeginUpload(ctx, &pb.BeginUploadRequest{OperationId: in.OperationID.String(), OwnerIdentityId: in.IdentityID.String(), Purpose: in.Purpose, DeclaredFilename: in.OriginalFilename, ResourceType: "resume_version", ResourceId: in.ResumeVersionID.String()})
	if err != nil {
		return resumefile.UploadResult{}, fmt.Errorf("begin File upload: %w", err)
	}
	observation, err := p.Observation(ctx, result.Upload)
	if err != nil {
		return resumefile.UploadResult{}, err
	}
	out := resumefile.UploadResult{Observation: observation}
	if part := result.FirstPart; part != nil && part.ExpiresAt != nil {
		out.Upload = &resumefile.UploadInstructions{URL: part.Url, Method: part.Method, Headers: part.Headers, ExpiresAt: part.ExpiresAt.AsTime()}
	}
	return out, nil
}
func (p *GRPCProvider) Lookup(ctx context.Context, operation uuid.UUID) (resumefile.Observation, error) {
	result, err := p.uploads.GetUploadOperation(ctx, &pb.GetUploadOperationRequest{OperationId: operation.String()})
	if status.Code(err) == codes.NotFound {
		return resumefile.Observation{Resolved: true, Exists: false}, nil
	}
	if err != nil {
		return resumefile.Observation{}, fmt.Errorf("lookup File upload: %w", err)
	}
	return p.Observation(ctx, result.Upload)
}
func (p *GRPCProvider) Complete(ctx context.Context, operation uuid.UUID) (resumefile.Observation, error) {
	current, err := p.uploads.GetUploadOperation(ctx, &pb.GetUploadOperationRequest{OperationId: operation.String()})
	if err != nil {
		return resumefile.Observation{}, err
	}
	if current.Upload == nil || current.Upload.Session == nil || current.Upload.File == nil {
		return resumefile.Observation{}, fmt.Errorf("File returned incomplete completion context")
	}
	if current.Upload.File.State != pb.FileState_FILE_STATE_UPLOADING {
		return p.Observation(ctx, current.Upload)
	}
	result, err := p.uploads.CompleteUpload(ctx, &pb.CompleteUploadRequest{UploadSessionId: current.Upload.Session.Id, ExpectedSessionVersion: current.Upload.Session.Version, ExpectedFileVersion: current.Upload.File.Version})
	if err != nil {
		return resumefile.Observation{}, fmt.Errorf("complete File upload: %w", err)
	}
	return p.Observation(ctx, result.Upload)
}
func (p *GRPCProvider) Release(ctx context.Context, in ReleaseRequest) error {
	current, err := p.uploads.GetUploadOperation(ctx, &pb.GetUploadOperationRequest{OperationId: in.UploadOperationID.String()})
	if err != nil {
		return fmt.Errorf("resolve File release: %w", err)
	}
	observation, err := p.Observation(ctx, current.Upload)
	if err != nil {
		return err
	}
	if observation.CandidateID != in.CandidateID || observation.ResumeVersionID != in.ResumeVersionID {
		return fmt.Errorf("release upload scope differs")
	}
	b := current.Upload.Binding
	_, err = p.bindings.ReleaseBinding(ctx, &pb.ReleaseBindingRequest{FileId: current.Upload.File.Id, BindingId: b.Id, OperationId: in.OperationID.String(), ExpectedFileVersion: current.Upload.File.Version, ExpectedBindingVersion: b.Version})
	if err != nil {
		return fmt.Errorf("release File binding: %w", err)
	}
	return nil
}
func (p *GRPCProvider) Download(ctx context.Context, in DownloadRequest) (resumefile.Download, error) {
	v, err := p.versions.Get(ctx, in.ResumeVersionID)
	if err != nil {
		return resumefile.Download{}, err
	}
	current, err := p.uploads.GetUploadOperation(ctx, &pb.GetUploadOperationRequest{OperationId: v.OperationID.String()})
	if err != nil {
		return resumefile.Download{}, err
	}
	observation, err := p.Observation(ctx, current.Upload)
	if err != nil {
		return resumefile.Download{}, err
	}
	if observation.CandidateID != in.CandidateID || observation.FileID != in.FileID || observation.ResumeVersionID != in.ResumeVersionID {
		return resumefile.Download{}, fmt.Errorf("download upload scope differs")
	}
	result, err := p.bindings.GetDownloadURL(ctx, &pb.GetDownloadURLRequest{FileId: in.FileID.String(), BindingId: current.Upload.Binding.Id})
	if err != nil {
		return resumefile.Download{}, err
	}
	if result.ExpiresAt == nil {
		return resumefile.Download{}, fmt.Errorf("File returned no download expiry")
	}
	return resumefile.Download{URL: result.Url, ExpiresAt: result.ExpiresAt.AsTime()}, nil
}
