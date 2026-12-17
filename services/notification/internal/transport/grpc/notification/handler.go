package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/domain/readmodel"
)

type Service interface {
	Schedule(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, content.Parameters, time.Time) (*job.Job, error)
	Cancel(context.Context, uuid.UUID, uuid.UUID, int64) (*job.Job, error)
	GetInbox(context.Context, uuid.UUID, int, *readmodel.Cursor) (readmodel.InboxPage, error)
	Subscribe(context.Context, uuid.UUID) (readmodel.Subscription, error)
}

type Handler struct {
	pb.UnimplementedNotificationServiceServer
	service        Service
	resyncInterval time.Duration
}

func NewHandler(service Service, resyncInterval time.Duration) (*Handler, error) {
	if service == nil || resyncInterval <= 0 {
		return nil, fmt.Errorf("notification handler service and positive resync interval are required")
	}
	return &Handler{service: service, resyncInterval: resyncInterval}, nil
}
