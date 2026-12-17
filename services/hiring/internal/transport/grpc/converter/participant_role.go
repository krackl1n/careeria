package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ParticipantRoleFromProto(value pb.ParticipantRole) (domain.ParticipantRole, error) {
	switch value {
	case pb.ParticipantRole_PARTICIPANT_ROLE_LEAD_INTERVIEWER:
		return domain.RoleLeadInterviewer, nil
	case pb.ParticipantRole_PARTICIPANT_ROLE_INTERVIEWER:
		return domain.RoleInterviewer, nil
	case pb.ParticipantRole_PARTICIPANT_ROLE_HIRING_MANAGER:
		return domain.RoleHiringManager, nil
	case pb.ParticipantRole_PARTICIPANT_ROLE_RECRUITER:
		return domain.RoleRecruiter, nil
	case pb.ParticipantRole_PARTICIPANT_ROLE_BAR_RAISER:
		return domain.RoleBarRaiser, nil
	case pb.ParticipantRole_PARTICIPANT_ROLE_OBSERVER:
		return domain.RoleObserver, nil
	case pb.ParticipantRole_PARTICIPANT_ROLE_CANDIDATE:
		return domain.RoleCandidate, nil
	default:
		return "", status.Error(codes.InvalidArgument, "invalid participant_role")
	}
}

func ParticipantRoleToProto(value domain.ParticipantRole) (pb.ParticipantRole, error) {
	switch value {
	case domain.RoleLeadInterviewer:
		return pb.ParticipantRole_PARTICIPANT_ROLE_LEAD_INTERVIEWER, nil
	case domain.RoleInterviewer:
		return pb.ParticipantRole_PARTICIPANT_ROLE_INTERVIEWER, nil
	case domain.RoleHiringManager:
		return pb.ParticipantRole_PARTICIPANT_ROLE_HIRING_MANAGER, nil
	case domain.RoleRecruiter:
		return pb.ParticipantRole_PARTICIPANT_ROLE_RECRUITER, nil
	case domain.RoleBarRaiser:
		return pb.ParticipantRole_PARTICIPANT_ROLE_BAR_RAISER, nil
	case domain.RoleObserver:
		return pb.ParticipantRole_PARTICIPANT_ROLE_OBSERVER, nil
	case domain.RoleCandidate:
		return pb.ParticipantRole_PARTICIPANT_ROLE_CANDIDATE, nil
	default:
		return 0, status.Error(codes.Internal, "invalid hiring resource participant_role")
	}
}
