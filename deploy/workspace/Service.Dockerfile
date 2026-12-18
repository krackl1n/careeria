FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY . /app/
USER nonroot:nonroot
ENTRYPOINT ["/app/service"]
