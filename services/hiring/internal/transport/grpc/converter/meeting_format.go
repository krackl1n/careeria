package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func MeetingFormatFromProto(value pb.MeetingFormat) (domain.MeetingFormat, error) {
	switch value {
	case pb.MeetingFormat_MEETING_FORMAT_ONLINE_LIVEKIT:
		return domain.FormatOnlineLiveKit, nil
	case pb.MeetingFormat_MEETING_FORMAT_ONSITE:
		return domain.FormatOnsite, nil
	case pb.MeetingFormat_MEETING_FORMAT_EXTERNAL_LINK:
		return domain.FormatExternalLink, nil
	default:
		return "", status.Error(codes.InvalidArgument, "invalid meeting_format")
	}
}

func MeetingFormatToProto(value domain.MeetingFormat) (pb.MeetingFormat, error) {
	switch value {
	case domain.FormatOnlineLiveKit:
		return pb.MeetingFormat_MEETING_FORMAT_ONLINE_LIVEKIT, nil
	case domain.FormatOnsite:
		return pb.MeetingFormat_MEETING_FORMAT_ONSITE, nil
	case domain.FormatExternalLink:
		return pb.MeetingFormat_MEETING_FORMAT_EXTERNAL_LINK, nil
	default:
		return 0, status.Error(codes.Internal, "invalid hiring resource meeting_format")
	}
}
