package main

import (
	"context"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"log"
	"time"
)

func check(err error) {
	if err != nil && status.Code(err) != codes.AlreadyExists {
		log.Fatal(err)
	}
}
func main() {
	conn, err := grpc.NewClient("identity:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	_, err = pb.NewSigningKeyAdminServiceClient(conn).CreateSigningKey(ctx, &pb.CreateSigningKeyRequest{}, grpc.WaitForReady(true))
	check(err)
	_, err = pb.NewOAuthClientAdminServiceClient(conn).CreatePublicOAuthClient(ctx, &pb.CreatePublicOAuthClientRequest{ClientId: "careeria-web-profile-http", Name: "Careeria Web", RedirectUris: []string{"http://127.0.0.1:13000/api/bff/auth/callback"}, Scopes: []string{"openid", "profile", "email", "phone"}, EnableRefreshTokens: true})
	check(err)
}
