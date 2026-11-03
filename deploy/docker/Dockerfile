# Digest-pinned build toolchain; runtime contains only commands and CA certificates.
ARG GO_IMAGE=golang:1.27.3-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5
FROM ${GO_IMAGE} AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY pkg/ ./pkg/
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY schemas/ ./schemas/
COPY tools/licenses/ ./tools/licenses/
COPY LICENSE NOTICE README.md THIRD_PARTY_NOTICES.md ./
RUN go run ./tools/licenses /licenses
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/aivact ./cmd/aivact \
 && CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/aivact-mcp ./cmd/aivact-mcp \
 && CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/aivact-api ./cmd/aivact-api \
 && CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/aivact-control ./cmd/aivact-control
RUN mkdir -p /runtime-state/tasks && chmod 0700 /runtime-state/tasks

FROM scratch AS runtime
ENV PATH=/usr/local/bin AIVACT_BIND=0.0.0.0 AIVACT_CONFIG=/etc/aivact/config.json
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /out/ /usr/local/bin/
COPY --from=builder /licenses/ /licenses/
# New Docker volumes inherit this empty, non-root-owned state layout. Bind mounts
# override it and require their own ownership/permission provisioning.
COPY --from=builder --chown=10001:10001 /runtime-state/ /state/
WORKDIR /app
USER 10001:10001
EXPOSE 8080
CMD ["aivact-api"]
