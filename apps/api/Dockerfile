FROM golang:1.27.3-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN GOWORK=off go mod download
COPY . .
RUN GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/receipts ./cmd/receipts \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/identity ./cmd/identity \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/inventory ./cmd/inventory \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed \
 && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/assign-role ./cmd/assign-role

FROM alpine:3.24
RUN apk add --no-cache ca-certificates curl tzdata \
 && addgroup -S -g 10001 fryto \
 && adduser -S -D -H -u 10001 -G fryto fryto
COPY --from=builder /out/server /usr/local/bin/fryto-api
COPY --from=builder /out/receipts /usr/local/bin/fryto-receipts
COPY --from=builder /out/identity /usr/local/bin/fryto-identity
COPY --from=builder /out/inventory /usr/local/bin/fryto-inventory
COPY --from=builder /out/migrate /usr/local/bin/fryto-migrate
COPY --from=builder /out/seed /usr/local/bin/fryto-seed
COPY --from=builder /out/assign-role /usr/local/bin/fryto-assign-role
ENV PORT=16000
USER fryto
EXPOSE 16000
HEALTHCHECK --interval=15s --timeout=3s --start-period=15s --retries=3 CMD curl -fsS http://127.0.0.1:16000/readyz || exit 1
ENTRYPOINT ["/usr/local/bin/fryto-api"]
