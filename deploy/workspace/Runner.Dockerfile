FROM golang:1.26.5-bookworm
ENV GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off
RUN go list -export -deps -f 'packagefile {{.ImportPath}}={{.Export}}' runtime fmt bufio bytes strings strconv math math/big math/bits os io sort slices maps container/heap container/list unicode unicode/utf8 encoding/json regexp time errors context sync > /etc/importcfg \
 && sed -i '/=$/d' /etc/importcfg \
 && chmod -R a+rX /root/.cache/go-build && chmod 711 /root /root/.cache \
 && cp "$(go env GOTOOLDIR)/compile" /usr/local/bin/compile \
 && cp "$(go env GOTOOLDIR)/link" /usr/local/bin/link
COPY *.wasm /opt/runtime/
ADD python-3.11.3.tar.gz /opt/runtime/
COPY service /app/service
USER 65532:65532
ENTRYPOINT ["/app/service"]
