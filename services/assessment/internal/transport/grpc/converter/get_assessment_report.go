package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

type GetAssessmentReportInput struct {
	SessionID uuid.UUID
	Limit     int
	Cursor    *readmodel.TimeCursor
}

func ToGetAssessmentReportInput(req *pb.GetAssessmentReportRequest, defaultSize int) (GetAssessmentReportInput, error) {
	var out GetAssessmentReportInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.SessionID, err = requestUUID(req.GetSessionId(), "session_id")
	if err != nil {
		return out, err
	}

	out.Limit = pageSize(req.GetPageSize(), defaultSize)

	out.Cursor, err = decodeCursor(req.GetPageToken(), pageScope{Collection: "report", ResourceID: out.SessionID})
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromGetAssessmentReportOutput(value readmodel.Report, sessionID uuid.UUID) (*pb.GetAssessmentReportResponse, error) {
	report, err := protoReport(value)
	if err != nil {
		return nil, err
	}

	token, err := encodeCursor(value.Next, pageScope{Collection: "report", ResourceID: sessionID})
	if err != nil {
		return nil, err
	}

	return &pb.GetAssessmentReportResponse{Report: report, NextPageToken: token}, nil
}
