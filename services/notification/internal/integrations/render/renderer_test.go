package render

import (
	"context"
	"strings"
	"testing"

	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/revision"
)

func TestRender(t *testing.T) {
	for _, tt := range []struct {
		name       string
		body       string
		parameters content.Parameters
		want       string
		invalid    bool
	}{
		{name: "plain text", body: "Hello {{.name}}", parameters: content.Parameters{"name": "<user>"}, want: "Hello <user>"}, {name: "missing key", body: "{{.missing}}", invalid: true}, {name: "syntax", body: "{{", invalid: true}, {name: "bound", body: strings.Repeat("a", 65), invalid: true}, {name: "empty", body: " ", invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			renderer, err := New(Config{MaxSubjectBytes: 16, MaxBodyBytes: 64})
			if err != nil {
				t.Fatal(err)
			}
			result, err := renderer.Render(context.Background(), &revision.Revision{SubjectTemplate: "Notice", BodyTemplate: tt.body}, tt.parameters)
			if (err != nil) != tt.invalid {
				t.Fatalf("unexpected result %v", err)
			}
			if !tt.invalid && result.Body != tt.want {
				t.Fatal(result.Body)
			}
		})
	}
}
