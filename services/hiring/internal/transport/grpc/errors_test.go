package grpc

import (
	"errors"
	"testing"

	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
)

func TestErrorResolverResolve(t *testing.T) {
	for _, tc := range []struct {
		name  string
		err   error
		code  codes.Code
		known bool
	}{
		{
			"not found",
			apperr.NotFound("missing", "resource not found", errors.New("private storage detail")),
			codes.NotFound,
			true,
		},
		{
			"version",
			apperr.New(apperr.TypeAborted, "version", "resource version changed", nil),
			codes.Aborted,
			true,
		},
		{"unknown", errors.New("private error"), codes.Unknown, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := NewErrorResolver().Resolve(tc.err)
			if ok != tc.known {
				t.Fatal("wrong classification")
			}
			if !ok {
				return
			}
			if got.Code != tc.code || len(got.Details) != 1 {
				t.Fatal("wrong transport projection")
			}
			info, ok := got.Details[0].(*errdetails.ErrorInfo)
			if !ok || info.Domain != "careeria.hiring" {
				t.Fatal("error details lost")
			}
		})
	}
}
