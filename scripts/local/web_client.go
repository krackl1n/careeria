package main

import (
	"fmt"
	"os"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func registerWebClient() {
	raw, err := os.ReadFile(".env")
	must(err)
	env = map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			env[k] = v
		}
	}
	ports["identity"] = setting("IDENTITY_GRPC_PUBLISHED_PORT", "50052")
	rpc("careeria.identity.admin.v1.SigningKeyAdminService", "CreateSigningKey", object{}, "")
	redirect := "http://localhost:" + setting("WEB_PORT", "3000") + "/api/bff/auth/callback"
	_, err = call("careeria.identity.admin.v1.OAuthClientAdminService", "CreatePublicOAuthClient", object{
		"client_id": "careeria-web-" + setting("WEB_PORT", "3000"), "name": "Careeria Web", "redirect_uris": []string{redirect},
		"scopes": []string{"openid", "profile"}, "enable_refresh_tokens": true,
	}, "")
	if status.Code(err) != codes.AlreadyExists {
		must(err)
	}
	fmt.Println("Careeria Web OAuth client ready")
}
