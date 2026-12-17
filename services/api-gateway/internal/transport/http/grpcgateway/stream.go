package grpcgateway

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	gatewayruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

func prepareStreamingResponse(ctx context.Context, writer http.ResponseWriter, _ proto.Message) error {
	method, ok := gatewayruntime.RPCMethod(ctx)
	if !ok {
		return nil
	}
	name := protoreflect.FullName(strings.ReplaceAll(strings.TrimPrefix(method, "/"), "/", "."))
	descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(name)
	if err != nil {
		return fmt.Errorf("resolve gateway method: %w", err)
	}
	rpc, ok := descriptor.(protoreflect.MethodDescriptor)
	if !ok || !rpc.IsStreamingServer() {
		return nil
	}
	if err := http.NewResponseController(writer).SetWriteDeadline(time.Time{}); err != nil {
		return fmt.Errorf("prepare streaming write deadline: %w", err)
	}
	return nil
}
