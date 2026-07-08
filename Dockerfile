# Stage 1: Builder (Alpine - lightweight)
FROM golang:1.24-alpine AS builder

WORKDIR /src

# Install minimal build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy dependency files first (layer caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
    go build -o /bot -ldflags="-s -w" ./cmd/bot

# Stage 2: Runtime (scratch - minimal image)
FROM scratch

# Copy CA certificates from builder for HTTPS requests
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# Copy timezone data for proper time handling
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy the binary
COPY --from=builder /bot /bot

EXPOSE 8080

ENTRYPOINT ["/bot"]
