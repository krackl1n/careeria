package grpcgateway

import (
	gatewayruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/metadata"
	"net/http/httptest"
	"testing"

	"github.com/krackl1n/careeria/ctxmeta"
	grpchttpresponse "github.com/krackl1n/careeria/grpc/httpresponse"
	"github.com/stretchr/testify/require"
)

func TestPrincipalMetadata(t *testing.T) {
	ctx := ctxmeta.WithPrincipal(t.Context(), ctxmeta.Principal{SubjectID: "user-1"})

	values := principalMetadata(ctx, nil)
	require.Equal(t, []string{"user-1"}, values.Get("x-principal-sub"))
	require.Empty(t, values.Get("x-tenant-id"))
}

func TestIncomingHeaderMatcher(t *testing.T) {
	for _, test := range []struct {
		name, mapped string
		allowed      bool
	}{
		{"Authorization", "", false},
		{"Grpc-Metadata-Authorization", "", false},
		{"Cookie", "cookie", true},
		{"X-Principal-Sub", "", false},
		{"Grpc-Metadata-X-Principal-Sub", "", false},
		{"grpc-metadata-x-principal-sub", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			key, ok := incomingHeaderMatcher(test.name)
			require.Equal(t, test.allowed, ok)
			require.Equal(t, test.mapped, key)
		})
	}
}

func TestOutgoingHeaderMatcherHidesHTTPResponseMetadata(t *testing.T) {
	for _, key := range []string{
		grpchttpresponse.StatusCodeMetadataKey,
		grpchttpresponse.LocationMetadataKey,
	} {
		mapped, ok := outgoingHeaderMatcher(key)
		require.False(t, ok)
		require.Empty(t, mapped)
	}
}

func TestGatewayAuthorizationMetadata(t *testing.T) {
	for _, tc := range []struct {
		name          string
		authorization string
	}{{"bearer", "Bearer access-token"}, {"confidential client", "Basic dGVzdDpzZWNyZXQ="}} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "http://localhost/oauth2/userinfo", nil)
			request.Header.Set("Authorization", tc.authorization)
			request.Header.Set("Grpc-Metadata-Authorization", "Bearer forged")
			mux := gatewayruntime.NewServeMux(gatewayruntime.WithIncomingHeaderMatcher(incomingHeaderMatcher))
			ctx, err := gatewayruntime.AnnotateContext(t.Context(), mux, request, "/careeria.identity.v1.OAuthService/GetUserInfo")
			require.NoError(t, err)
			md, _ := metadata.FromOutgoingContext(ctx)
			require.Equal(t, []string{tc.authorization}, md.Get("authorization"))
		})
	}
}
