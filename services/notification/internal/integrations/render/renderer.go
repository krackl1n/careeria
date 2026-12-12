package render

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"text/template"

	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/revision"
)

var ErrTemplate = errors.New("notification template rendering failed")

type Config struct {
	MaxSubjectBytes int
	MaxBodyBytes    int
}

func (c Config) Validate() error {
	if c.MaxSubjectBytes < 1 || c.MaxBodyBytes < 1 {
		return fmt.Errorf("notification render limits must be positive")
	}
	return nil
}

type Renderer struct{ config Config }

func New(c Config) (*Renderer, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &Renderer{config: c}, nil
}

type boundedWriter struct {
	ctx       context.Context
	buffer    bytes.Buffer
	remaining int
}

func (w *boundedWriter) Write(p []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	if len(p) > w.remaining {
		return 0, ErrTemplate
	}
	w.remaining -= len(p)
	return w.buffer.Write(p)
}

func render(ctx context.Context, name, source string, parameters content.Parameters, limit int) (string, error) {
	t, err := template.New(name).Option("missingkey=error").Parse(source)
	if err != nil {
		return "", ErrTemplate
	}
	out := &boundedWriter{ctx: ctx, remaining: limit}
	if err := t.Execute(out, parameters); err != nil {
		return "", ErrTemplate
	}
	return out.buffer.String(), nil
}

func (r *Renderer) Render(ctx context.Context, rev *revision.Revision, parameters content.Parameters) (content.Message, error) {
	if rev == nil {
		return content.Message{}, ErrTemplate
	}
	subject, err := render(ctx, "subject", rev.SubjectTemplate, parameters, r.config.MaxSubjectBytes)
	if err != nil {
		return content.Message{}, err
	}
	body, err := render(ctx, "body", rev.BodyTemplate, parameters, r.config.MaxBodyBytes)
	if err != nil {
		return content.Message{}, err
	}
	result := content.Message{Subject: subject, Body: body}
	if err := result.Validate(); err != nil {
		return content.Message{}, ErrTemplate
	}
	return result, nil
}
