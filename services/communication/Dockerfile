ARG GO_VERSION=1.26.5
FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /workspace
ENV CGO_ENABLED=0 GOWORK=off
COPY packages/go ./packages/go
COPY services/communication ./services/communication
WORKDIR /workspace/services/communication
RUN go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/service && \
    go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
WORKDIR /app
COPY --from=build /out/ /app/
COPY --from=build /workspace/services/communication/configs /app/configs
USER nonroot:nonroot

FROM runtime AS migrate
ENTRYPOINT ["/app/migrate"]

FROM runtime AS service
EXPOSE 50059
ENTRYPOINT ["/app/service"]
