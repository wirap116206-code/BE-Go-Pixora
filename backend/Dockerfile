
# Stage 1: Build aplikasi Go
FROM golang:1.27.1 AS builder

WORKDIR /app

# Salin dependency
COPY go.mod go.sum ./

# Download dependency
RUN go mod download

# Salin source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o server ./cmd/api


# Stage 2: Production image
FROM alpine:latest

WORKDIR /app

# Install sertifikat untuk koneksi SSL/TLS
RUN apk add --no-cache ca-certificates

# Salin binary dari builder
COPY --from=builder /app/server .

# Jalankan aplikasi
EXPOSE 8080

CMD ["./server"]
