# Stage 1: Build the binary and gather OS dependencies
FROM golang:1.22-alpine AS builder

# 1. Install required OS dependencies and create a non-root user
RUN apk update && apk add --no-cache ca-certificates tzdata && \
    adduser -D -g '' appuser

WORKDIR /app

# 2. Leverage Docker Layer Caching
# Copying only the dependency files first prevents Docker from re-downloading 
# all Go modules every time you change a single line of code.
COPY go.work go.work.sum ./
COPY apps/tracking-engine/go.mod apps/tracking-engine/go.sum ./apps/tracking-engine/
COPY packages/shared-go/go.mod packages/shared-go/go.sum ./packages/shared-go/
COPY apps/telegram-bot/go.mod apps/telegram-bot/go.sum ./apps/telegram-bot/

WORKDIR /app/apps/tracking-engine
RUN go mod download

# 3. Copy the actual source code
WORKDIR /app
COPY apps/tracking-engine apps/tracking-engine/
COPY packages/shared-go packages/shared-go/
COPY apps/telegram-bot apps/telegram-bot/ 

# 4. Build the statically linked binary
WORKDIR /app/apps/tracking-engine
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /go/bin/engine cmd/server/main.go

# Stage 2: Minimal Production Image
FROM scratch

# 5. Import OS files from the builder stage
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

# 6. Import the compiled Go binary
COPY --from=builder /go/bin/engine /engine

# 7. Run as an unprivileged user (CRITICAL for production security)
USER appuser:appuser

EXPOSE 8080
ENTRYPOINT ["/engine"]