package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type GetMyAssignedAssessmentsInput struct {
	Statuses []session.Status
	Limit    int
	Cursor   *readmodel.TimeCursor
}

func ToGetMyAssignedAssessmentsInput(req *pb.GetMyAssignedAssessmentsRequest, actor uuid.UUID, defaultSize int) (GetMyAssignedAssessmentsInput, error) {
	var out GetMyAssignedAssessmentsInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.Statuses = make([]session.Status, len(req.GetStatuses()))
	for i, filter := range req.GetStatuses() {
		out.Statuses[i], err = sessionStatus(filter)
		if err != nil {
			return out, err
		}
	}

	out.Limit = pageSize(req.GetPageSize(), defaultSize)

	out.Cursor, err = decodeCursor(req.GetPageToken(), assignedScope(actor, out.Statuses))
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromGetMyAssignedAssessmentsOutput(value readmodel.AssignedPage, actor uuid.UUID, filters []session.Status) (*pb.GetMyAssignedAssessmentsResponse, error) {
	items := make([]*pb.AssignedAssessment, len(value.Assessments))
	for i, item := range value.Assessments {
		current, err := protoSession(item.Session)
		if err != nil {
			return nil, err
		}

		overview, err := protoOverview(item.Overview)
		if err != nil {
			return nil, err
		}

		items[i] = &pb.AssignedAssessment{Session: current, Overview: overview}
	}

	token, err := encodeCursor(value.Next, assignedScope(actor, filters))
	if err != nil {
		return nil, err
	}

	return &pb.GetMyAssignedAssessmentsResponse{Assessments: items, NextPageToken: token}, nil
}
