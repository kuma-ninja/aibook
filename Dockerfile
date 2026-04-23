# Stage 1: Builder
FROM golang:1.24-bookworm AS builder

WORKDIR /src

# Copy dependency files first (layer caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
    go build -o /bot -ldflags="-s -w" ./cmd/bot

# Stage 2: Runtime
FROM debian:bookworm-slim

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*

RUN groupadd -r aibook && useradd -r -g aibook -d /app aibook

WORKDIR /app

RUN mkdir -p /app/books /app/data && chown -R aibook:aibook /app

COPY --from=builder /bot /app/bot

USER aibook

EXPOSE 8080

ENTRYPOINT ["/app/bot"]
