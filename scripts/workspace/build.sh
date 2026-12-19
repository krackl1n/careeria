#!/bin/sh
set -eu
export GOOS=linux CGO_ENABLED=0
case "$(docker info --format '{{.Architecture}}')" in
  aarch64|arm64) export GOARCH=arm64 ;;
  x86_64|amd64) export GOARCH=amd64 ;;
  *) echo "Unsupported Docker architecture" >&2; exit 1 ;;
esac
for service in identity api-gateway company candidate vacancy hiring communication notification assessment file; do
  dir=".local/workspace/build/$service"
  mkdir -p "$dir/configs"
  cp deploy/workspace/Service.Dockerfile "$dir/Dockerfile"
  cp "services/$service/configs/config.yaml" "$dir/configs/"
  echo "Building $service"
  if [ "$service" = api-gateway ]; then
    go build -trimpath -ldflags="-s -w" -o "$dir/service" ./services/api-gateway/cmd/gateway
  else
    go build -trimpath -ldflags="-s -w" -o "$dir/" "./services/$service/cmd/service" "./services/$service/cmd/migrate"
  fi
done
go build -trimpath -ldflags="-s -w" -o .local/workspace/build/identity/provision scripts/workspace/client.go
mkdir -p .local/workspace/build/runner
sh scripts/workspace/runtimes.sh
cp deploy/workspace/Runner.Dockerfile .local/workspace/build/runner/Dockerfile
go build -trimpath -ldflags="-s -w" -o .local/workspace/build/runner/service ./services/runner
