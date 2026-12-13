package file

import (
	"fmt"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
)

type Client struct {
	client   pb.FileBindingServiceClient
	attempts int
}

func NewClient(client pb.FileBindingServiceClient, attempts int) (*Client, error) {
	if client == nil || attempts < 1 {
		return nil, fmt.Errorf("File gRPC client and positive retry attempts are required")
	}
	return &Client{client: client, attempts: attempts}, nil
}
