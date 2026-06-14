# Build stage
FROM golang:1.24 AS builder

WORKDIR /app

# Copy dependency files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary with CGO enabled (required for go-sqlite3)
RUN CGO_ENABLED=1 GOOS=linux go build -o main -ldflags="-s -w" ./cmd/api

# Runtime stage
FROM debian:bookworm-slim

WORKDIR /app

# Install required runtime libraries for CGO/SQLite and wget for healthchecks
RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates sqlite3 wget && \
    rm -rf /var/lib/apt/lists/*

# Copy binary from builder
COPY --from=builder /app/main .

# Create data directory for SQLite database
RUN mkdir -p /app/data

EXPOSE 8080

CMD ["./main"]
