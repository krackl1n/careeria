package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func ResumeValue(s resume.Resume) *pb.Resume {
	return &pb.Resume{
		ResumeId:        s.ID.String(),
		CandidateId:     s.CandidateID.String(),
		Title:           s.Title,
		Language:        s.Language,
		Lifecycle:       enumValue[pb.ResumeLifecycle](string(s.Lifecycle), "RESUME_LIFECYCLE_", pb.ResumeLifecycle_value),
		ActiveVersionId: idString(s.ActiveVersionID),
		Version:         s.Version,
		CreatedAt:       stamp(s.CreatedAt),
		UpdatedAt:       stamp(s.UpdatedAt),
	}
}

func Resume(r *resume.Resume) *pb.Resume {
	if r == nil {
		return nil
	}

	return ResumeValue((*r))
}

func VersionValue(s resumeversion.Version) *pb.ResumeVersion {
	out := &pb.ResumeVersion{
		ResumeVersionId:  s.ID.String(),
		ResumeId:         s.ResumeID.String(),
		Ordinal:          s.Ordinal,
		OperationId:      s.OperationID.String(),
		FileId:           idString(s.FileID),
		Status:           enumValue[pb.ResumeVersionStatus](string(s.Status), "RESUME_VERSION_STATUS_", pb.ResumeVersionStatus_value),
		OriginalFilename: s.OriginalFilename,
		Version:          s.Version,
		CreatedAt:        stamp(s.CreatedAt),
		UpdatedAt:        stamp(s.UpdatedAt),
		ReadyAt:          optionalStamp(s.ReadyAt),
	}
	if m := s.Verified; m != nil {
		out.VerifiedMetadata = &pb.VerifiedFileMetadata{
			MimeType:  m.MIMEType,
			SizeBytes: m.SizeBytes,
			Checksum:  m.Checksum,
		}
	}

	return out
}

func Version(v *resumeversion.Version) *pb.ResumeVersion {
	if v == nil {
		return nil
	}

	return VersionValue((*v))
}

func ResumePreferenceValue(s resumepreference.Preference) *pb.CandidateResumePreference {
	return &pb.CandidateResumePreference{
		CandidateId:     s.CandidateID.String(),
		PrimaryResumeId: idString(s.PrimaryResumeID),
		Version:         s.Version,
		UpdatedAt:       stamp(s.UpdatedAt),
	}
}

func ResumePreference(p *resumepreference.Preference) *pb.CandidateResumePreference {
	if p == nil {
		return nil
	}

	return ResumePreferenceValue((*p))
}

func Upload(u *file.UploadInstructions) *pb.UploadInstructions {
	if u == nil {
		return nil
	}

	headers := make(map[string]string, len(u.Headers))
	for k, v := range u.Headers {
		headers[k] = v
	}

	return &pb.UploadInstructions{
		Url:       u.URL,
		Method:    u.Method,
		Headers:   headers,
		ExpiresAt: stamp(u.ExpiresAt),
	}
}
