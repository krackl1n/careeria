#!/bin/sh
set -eu
export GOOS=linux CGO_ENABLED=0
case "$(docker info --format '{{.Architecture}}')" in
  aarch64|arm64) export GOARCH=arm64 ;;
  x86_64|amd64) export GOARCH=amd64 ;;
  *) echo "Unsupported Docker architecture" >&2; exit 1 ;;
esac
go test -c -o .local/runner-test ./services/runner
docker run --rm --network none --read-only --tmpfs /tmp:rw,noexec,size=96m,mode=1777 --memory 512m --cpus=1.5 --cap-drop ALL --security-opt no-new-privileges -e RUNNER_TEST_WASI=1 -v "$PWD/.local/runner-test:/check:ro" --entrypoint /check careeria-runner:local -test.v
