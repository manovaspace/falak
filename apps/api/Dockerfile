FROM golang:1.27.4-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
ARG API_VERSION=0.0.0-dev
ARG BUILD_COMMIT=local
ARG BUILD_TIMESTAMP=
RUN GOWORK=off go mod download
COPY . .
RUN GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/manovaspace/falak/apps/api/internal/versioning.releaseVersion=${API_VERSION} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildCommit=${BUILD_COMMIT} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildTimestamp=${BUILD_TIMESTAMP}" -o /out/server ./cmd/server \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/manovaspace/falak/apps/api/internal/versioning.releaseVersion=${API_VERSION} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildCommit=${BUILD_COMMIT} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildTimestamp=${BUILD_TIMESTAMP}" -o /out/expenses ./cmd/expenses \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/manovaspace/falak/apps/api/internal/versioning.releaseVersion=${API_VERSION} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildCommit=${BUILD_COMMIT} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildTimestamp=${BUILD_TIMESTAMP}" -o /out/identity ./cmd/identity \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/manovaspace/falak/apps/api/internal/versioning.releaseVersion=${API_VERSION} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildCommit=${BUILD_COMMIT} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildTimestamp=${BUILD_TIMESTAMP}" -o /out/inventory ./cmd/inventory \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/manovaspace/falak/apps/api/internal/versioning.releaseVersion=${API_VERSION} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildCommit=${BUILD_COMMIT} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildTimestamp=${BUILD_TIMESTAMP}" -o /out/mcp ./cmd/mcp \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/manovaspace/falak/apps/api/internal/versioning.releaseVersion=${API_VERSION} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildCommit=${BUILD_COMMIT} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildTimestamp=${BUILD_TIMESTAMP}" -o /out/migrate ./cmd/migrate \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/manovaspace/falak/apps/api/internal/versioning.releaseVersion=${API_VERSION} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildCommit=${BUILD_COMMIT} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildTimestamp=${BUILD_TIMESTAMP}" -o /out/seed ./cmd/seed \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/manovaspace/falak/apps/api/internal/versioning.releaseVersion=${API_VERSION} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildCommit=${BUILD_COMMIT} -X github.com/manovaspace/falak/apps/api/internal/versioning.buildTimestamp=${BUILD_TIMESTAMP}" -o /out/assign-role ./cmd/assign-role

FROM alpine:3.25
RUN apk add --no-cache ca-certificates curl tzdata \
 && addgroup -S -g 10001 falak \
 && adduser -S -D -H -u 10001 -G falak falak
COPY --from=builder /out/server /usr/local/bin/falak-api
COPY --from=builder /out/expenses /usr/local/bin/falak-expenses
COPY --from=builder /out/identity /usr/local/bin/falak-identity
COPY --from=builder /out/inventory /usr/local/bin/falak-inventory
COPY --from=builder /out/mcp /usr/local/bin/falak-mcp
COPY --from=builder /out/migrate /usr/local/bin/falak-migrate
COPY --from=builder /out/seed /usr/local/bin/falak-seed
COPY --from=builder /out/assign-role /usr/local/bin/falak-assign-role
ENV PORT=10101
USER falak
EXPOSE 10101
HEALTHCHECK --interval=15s --timeout=3s --start-period=15s --retries=3 CMD curl -fsS http://127.0.0.1:10101/readyz || exit 1
ENTRYPOINT ["/usr/local/bin/falak-api"]
