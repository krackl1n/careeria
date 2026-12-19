package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Application(value *a.JobApplication) (*pb.Application, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing application")
	}
	stage, err := PipelineStageToProto(value.CurrentStage)
	if err != nil {
		return nil, err
	}
	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}
	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &pb.Application{
		Id:                 value.ID.String(),
		VacancyId:          value.VacancyID.String(),
		CandidateId:        value.CandidateID.String(),
		SubmissionRevision: value.SubmissionRevision, VacancyTitle: value.VacancyTitle, CompanyId: value.CompanyID, CompanyName: value.CompanyName,
		ReviewStatus: value.ReviewStatus, ReviewVacancyTitle: value.ReviewVacancyTitle,
		ResumeId: value.ResumeID, ResumeVersionId: value.ResumeVersionID, ResumeTitle: value.ResumeTitle, CoverLetter: value.CoverLetter,
		CurrentStage: stage,
		Version:      value.Version,
		CreatedAt:    created,
		UpdatedAt:    updated,
	}, nil
}

func StageTransition(value a.StageTransition) (*pb.StageTransition, error) {
	var from pb.PipelineStage
	var err error
	if value.FromStage != "" {
		from, err = PipelineStageToProto(value.FromStage)
		if err != nil {
			return nil, err
		}
	}
	to, err := PipelineStageToProto(value.ToStage)
	if err != nil {
		return nil, err
	}
	at, err := responseTime(value.ChangedAt)
	if err != nil {
		return nil, err
	}
	return &pb.StageTransition{
		Id:        value.ID.String(),
		FromStage: from,
		ToStage:   to,
		ChangedBy: value.ChangedBy.String(),
		ChangedAt: at,
		Reason:    value.Reason,
	}, nil
}
