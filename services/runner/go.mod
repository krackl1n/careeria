module github.com/krackl1n/careeria/services/runner

go 1.26.5

require (
	github.com/jackc/pgx/v5 v5.10.0
	github.com/krackl1n/careeria/contracts v0.0.0
	github.com/tetratelabs/wazero v1.11.0
	google.golang.org/grpc v1.82.1
)

require (
	github.com/envoyproxy/protoc-gen-validate v1.3.3 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	golang.org/x/net v0.57.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260819154853-08b0e4226688 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/krackl1n/careeria/contracts => ../../packages/go/contracts
