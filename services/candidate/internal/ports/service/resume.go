package service

import (
	"context"
	"time"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type Resume interface {
	CancelResumeUpload(ctx context.Context, in command.CancelUpload) (*resumeversion.Version, error)
	RenameResume(ctx context.Context, in command.RenameResume) (command.ResumeResult, error)
	SetPrimaryResume(ctx context.Context, in command.SetPrimaryResume) (command.PrimaryResult, error)
	DeleteResume(ctx context.Context, in command.DeleteResume) (command.DeleteResult, error)
	ActivateResumeVersion(ctx context.Context, in command.ActivateVersion) (command.ResumeResult, error)
	BeginResumeVersionUpload(ctx context.Context, in command.BeginVersionUpload) (command.UploadResult, error)
	CompleteResumeUpload(ctx context.Context, in command.CompleteUpload) (command.UploadResult, error)
	BeginResumeUpload(ctx context.Context, in command.BeginResumeUpload) (command.UploadResult, error)
	Reconcile(ctx context.Context, before time.Time, limit int) error
}
