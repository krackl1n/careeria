package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
)

func Upload(value readmodel.Upload) (*pb.FileUploadObservation, error) {
	if value.File == nil || value.Session == nil || value.Binding == nil {
		return nil, status.Error(codes.Internal, "incomplete upload observation")
	}
	if value.Session.FileID != value.File.ID || value.Binding.FileID != value.File.ID || value.Session.InitialBindingID != value.Binding.ID {
		return nil, status.Error(codes.Internal, "inconsistent upload observation")
	}
	f, err := File(value.File)
	if err != nil {
		return nil, err
	}
	session, err := Session(value.Session)
	if err != nil {
		return nil, err
	}
	binding, err := Binding(value.Binding)
	if err != nil {
		return nil, err
	}
	return &pb.FileUploadObservation{File: f, Session: session, Binding: binding}, nil
}
