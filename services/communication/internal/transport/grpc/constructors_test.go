package grpc

import (
	"testing"

	conversationhandler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/conversation"
	messaginghandler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/messaging"
)

func TestNewHandlers(t *testing.T) {
	for _, tt := range []struct {
		name    string
		size    int
		missing bool
		invalid bool
	}{
		{name: "configured default", size: 7},
		{name: "missing service", size: 7, missing: true, invalid: true},
		{name: "missing default", size: 0, invalid: true},
		{name: "default exceeds protocol limit", size: 101, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var conversations conversationhandler.Service = &businessStub{}
			var messages messaginghandler.Service = &businessStub{}
			if tt.missing {
				conversations = nil
				messages = nil
			}
			_, err := conversationhandler.NewHandler(conversations, tt.size)
			if (err != nil) != tt.invalid {
				t.Fatalf("conversation constructor: %v", err)
			}
			_, err = messaginghandler.NewHandler(messages, tt.size)
			if (err != nil) != tt.invalid {
				t.Fatalf("messaging constructor: %v", err)
			}
		})
	}
}
