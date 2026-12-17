package grpcgateway

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/krackl1n/careeria/ctxmeta"
	"github.com/krackl1n/careeria/http/handler"
	"github.com/stretchr/testify/require"
)

type authenticatorStub struct {
	principal ctxmeta.Principal
	err       error
	calls     int
}

func (a *authenticatorStub) Authenticate(*http.Request) (ctxmeta.Principal, error) {
	a.calls++
	return a.principal, a.err
}

func TestOptionalAuthenticationSkipsRequestWithoutBearerToken(t *testing.T) {
	authenticator := &authenticatorStub{err: errors.New("must not be called")}
	called := false

	middleware := optionalAuthentication(authenticator, handler.NewErrorHandler(nil))
	next := middleware(func(writer http.ResponseWriter, request *http.Request, _ map[string]string) {
		called = true
		_, ok := ctxmeta.PrincipalFromContext(request.Context())
		require.False(t, ok)
		writer.WriteHeader(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	next(recorder, httptest.NewRequest(http.MethodPost, "/oauth2/token", nil), nil)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	require.True(t, called)
	require.Zero(t, authenticator.calls)
}

func TestOptionalAuthenticationAuthenticatesBearer(t *testing.T) {
	authenticator := &authenticatorStub{principal: ctxmeta.Principal{SubjectID: "user-1"}}
	called := false

	middleware := optionalAuthentication(authenticator, handler.NewErrorHandler(nil))
	next := middleware(func(writer http.ResponseWriter, request *http.Request, _ map[string]string) {
		called = true
		principal, ok := ctxmeta.PrincipalFromContext(request.Context())
		require.True(t, ok)
		require.Equal(t, "user-1", principal.SubjectID)
		writer.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/oauth2/userinfo", nil)
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()
	next(recorder, request, nil)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	require.True(t, called)
	require.Equal(t, 1, authenticator.calls)
}

func TestOptionalAuthenticationRejectsInvalidBearerToken(t *testing.T) {
	authenticator := &authenticatorStub{err: errors.New("invalid token")}
	called := false

	middleware := optionalAuthentication(authenticator, handler.NewErrorHandler(nil))
	next := middleware(func(http.ResponseWriter, *http.Request, map[string]string) {
		called = true
	})

	request := httptest.NewRequest(http.MethodGet, "/oauth2/userinfo", nil)
	request.Header.Set("Authorization", "Bearer invalid")
	recorder := httptest.NewRecorder()
	next(recorder, request, nil)

	require.Equal(t, http.StatusUnauthorized, recorder.Code)
	require.JSONEq(t, `{"error":{"code":"unauthorized","message":"Unauthorized"}}`, recorder.Body.String())
	require.False(t, called)
	require.Equal(t, 1, authenticator.calls)
}

func TestOptionalAuthenticationDoesNotTreatBasicCredentialsAsBearer(t *testing.T) {
	authenticator := &authenticatorStub{err: errors.New("must not be called")}
	called := false
	middleware := optionalAuthentication(authenticator, handler.NewErrorHandler(nil))
	next := middleware(func(writer http.ResponseWriter, _ *http.Request, _ map[string]string) {
		called = true
		writer.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodPost, "/oauth2/token", nil)
	request.Header.Set("Authorization", "Basic credentials")
	recorder := httptest.NewRecorder()
	next(recorder, request, nil)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	require.True(t, called)
	require.Zero(t, authenticator.calls)
}

func TestOptionalAuthenticationRejectsDuplicateAuthorization(t *testing.T) {
	for _, headers := range [][]string{{"Bearer valid", "Bearer invalid"}, {"Basic credentials", "Bearer token"}} {
		t.Run(headers[0], func(t *testing.T) {
			authenticator := &authenticatorStub{principal: ctxmeta.Principal{SubjectID: "user-1"}}
			next := optionalAuthentication(authenticator, handler.NewErrorHandler(nil))(func(http.ResponseWriter, *http.Request, map[string]string) { t.Fatal("handler must not be called") })
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, header := range headers {
				request.Header.Add("Authorization", header)
			}
			recorder := httptest.NewRecorder()
			next(recorder, request, nil)
			require.Equal(t, http.StatusUnauthorized, recorder.Code)
			require.Zero(t, authenticator.calls)
		})
	}
}
