package converter

import (
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
)

func assessmentTasks(values []*pb.AssessmentTaskInput, revisionID uuid.UUID) ([]task.Task, error) {
	items := make([]task.Task, len(values))
	for i, value := range values {
		id, err := requestUUID(value.GetId(), fmt.Sprintf("tasks[%d].id", i))
		if err != nil {
			return nil, err
		}

		var fileID uuid.UUID
		if value.TestSuiteFileId != nil {
			fileID, err = requestUUID(value.GetTestSuiteFileId(), fmt.Sprintf("tasks[%d].test_suite_file_id", i))
			if err != nil {
				return nil, err
			}
		}

		items[i], err = task.New(
			id, revisionID, value.GetTitle(), value.GetInstructions(), fileID,
			value.GetMaxScoreHundredths(), value.GetPosition(), value.GetAllowedLanguages(),
		)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid tasks[%d]", i)
		}
	}

	return items, nil
}

func protoAssessmentTasks(values []task.Task) []*pb.AssessmentTask {
	items := make([]*pb.AssessmentTask, len(values))
	for i, value := range values {
		items[i] = &pb.AssessmentTask{
			Id:                 value.ID().String(),
			Title:              value.Title(),
			Instructions:       value.Instructions(),
			MaxScoreHundredths: value.MaximumScore(),
			Position:           value.Position(),
			AllowedLanguages:   value.Languages(),
		}

		if id := value.TestSuiteFileID(); id != uuid.Nil {
			fileID := id.String()
			items[i].TestSuiteFileId = &fileID
		}
	}

	return items
}

func protoSessionTasks(values []readmodel.Task) []*pb.SessionTask {
	items := make([]*pb.SessionTask, len(values))
	for i, value := range values {
		items[i] = &pb.SessionTask{
			Id:                 value.ID.String(),
			Title:              value.Title,
			Instructions:       value.Instructions,
			MaxScoreHundredths: value.MaximumScore,
			Position:           value.Position,
			AllowedLanguages:   value.Languages,
		}
	}

	return items
}
