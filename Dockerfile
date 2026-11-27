# syntax=docker/dockerfile:1

# ==========================================
# Build Stage
# ==========================================
FROM golang:alpine AS builder

WORKDIR /app

# Install build essentials and SSL certs
RUN apk add --no-cache ca-certificates git

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and embedded assets
COPY . .

# Compile self-contained static binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o ascii-art .

# ==========================================
# Final Production Runtime Stage
# ==========================================
FROM alpine:3.20

WORKDIR /app

# Security: run as non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy CA certs and binary
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/ascii-art /app/ascii-art
COPY --from=builder /app/testdata /app/testdata

USER appuser

ENV PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/healthz || exit 1

ENTRYPOINT ["/app/ascii-art"]
