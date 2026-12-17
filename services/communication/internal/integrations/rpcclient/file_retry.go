package rpcclient

import (
	"context"
	"time"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	interceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"github.com/krackl1n/careeria/retry"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func FileRetry(attempts int, delay time.Duration) interceptor.UnaryRetryFunc {
	return func(ctx context.Context, method string, invoke func(context.Context) error) error {
		switch method {
		case pb.FileBindingService_InspectFileForBinding_FullMethodName,
			pb.FileBindingService_BindFile_FullMethodName,
			pb.FileBindingService_GetFileBinding_FullMethodName,
			pb.FileBindingService_ReleaseBinding_FullMethodName,
			pb.FileBindingService_ResolveBindingRelease_FullMethodName,
			pb.FileBindingService_GetDownloadURL_FullMethodName:
			return retry.DoError(ctx, retry.Config[struct{}]{
				MaxAttempts: attempts,
				Backoff:     retry.Exponential(delay, delay*4),
				RetryIf:     func(_ struct{}, err error) bool { return status.Code(err) == codes.Unavailable },
			}, invoke)
		default:
			return invoke(ctx)
		}
	}
}
