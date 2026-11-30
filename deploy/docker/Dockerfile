# Digest-pinned build toolchain; runtime contains only commands and CA certificates.
ARG GO_IMAGE=golang:1.27.4-bookworm@sha256:ce59b41415e2524ae99926fe1f37ce48ba8c194dcbd2a56a65436cdcefa2bd34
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
