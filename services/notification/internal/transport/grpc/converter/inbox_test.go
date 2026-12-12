package converter

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/services/notification/internal/domain/readmodel"
)

func TestToInbox(t *testing.T) {
	for _, tt := range []struct {
		name      string
		foreign   bool
		malformed bool
		want      codes.Code
	}{
		{name: "own cursor"},
		{name: "another recipient", foreign: true, want: codes.InvalidArgument},
		{name: "invalid cursor", malformed: true, want: codes.InvalidArgument},
	} {
		t.Run(tt.name, func(t *testing.T) {
			recipient := uuid.New()
			page := readmodel.InboxPage{Next: &readmodel.Cursor{Time: time.Now().UTC(), ID: uuid.New()}}
			response, err := FromInbox(page, recipient)
			if err != nil {
				t.Fatal(err)
			}
			if tt.foreign {
				recipient = uuid.New()
			}
			if tt.malformed {
				response.NextPageToken = base64.RawURLEncoding.EncodeToString([]byte(`{"version":1}`))
			}
			limit, cursor, err := ToInbox(&pb.GetInboxRequest{PageSize: 10, PageToken: response.NextPageToken}, recipient)
			if status.Code(err) != tt.want {
				t.Fatalf("want %s, got %v", tt.want, err)
			}
			if err == nil && (limit != 10 || cursor.ID != page.Next.ID || !cursor.Time.Equal(page.Next.Time)) {
				t.Fatal("cursor changed")
			}
		})
	}
}
