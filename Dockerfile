# Build Stage
FROM golang:1.24-alpine AS builder

# Install build dependencies (gcc required for CGO/SQLite)
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Copy dependency checksums first
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build the binary
# CGO_ENABLED=0 is preferred for static binaries, but if using modernc.org/sqlite, it works without CGO.
# If using mattn/go-sqlite3, CGO is needed. The project uses modernc.org/sqlite.
RUN CGO_ENABLED=0 go build -o /bin/telewhat ./cmd/telewhat

# Run Stage
FROM alpine:3.19

# Install runtime dependencies
# ffmpeg is required for video splitting
RUN apk add --no-cache ffmpeg ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /bin/telewhat ./telewhat

# Expose Dashboard Port
EXPOSE 8082

# Volumes for DB
VOLUME ["/app/data"]

# Entrypoint
CMD ["./telewhat"]
