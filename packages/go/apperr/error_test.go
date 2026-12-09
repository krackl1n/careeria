package apperr

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestWrap(t *testing.T) {
	root := New(TypeAlreadyExists, "education_exists", "education already exists", nil)
	for _, tt := range []struct {
		name   string
		source error
	}{{"nil", nil}, {"classified error", root}, {"multiple operations", fmt.Errorf("repository create: %w", root)}} {
		t.Run(tt.name, func(t *testing.T) {
			result := Wrap("add education", tt.source)
			if tt.source == nil {
				if result != nil {
					t.Fatal("nil became an error")
				}
				return
			}
			if !errors.Is(result, root) || !strings.Contains(result.Error(), "add education") {
				t.Fatal("operation context or cause was lost")
			}
			value, ok := As(result)
			if !ok || value.Type() != TypeAlreadyExists || value.Code() != "education_exists" || value.Message() != "education already exists" {
				t.Fatal("classification or public message was lost")
			}
		})
	}
}

func TestNew(t *testing.T) {
	for _, tt := range []struct {
		name        string
		kind        Type
		code        string
		message     string
		want        Type
		wantCode    string
		wantMessage string
	}{
		{"specified", TypeAborted, "version_conflict", "version changed", TypeAborted, "version_conflict", "version changed"},
		{"defaults", TypeUnknown, " ", " ", TypeInternal, "internal_error", "internal error"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := New(tt.kind, tt.code, tt.message, nil)
			if result.Type() != tt.want || result.Code() != tt.wantCode || result.Message() != tt.wantMessage {
				t.Fatalf("unexpected classification: %v", result)
			}
		})
	}
}
