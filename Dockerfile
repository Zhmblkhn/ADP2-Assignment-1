# =============================================================================
# Stage 1: Builder
# Compiles the Go binary with all dependencies.
# Build arg SERVICE_PATH points to the service directory inside the module,
# e.g. --build-arg SERVICE_PATH=./cmd  (default for every service)
# =============================================================================
FROM golang:1.25-alpine AS builder

# Install git (needed for private modules) and ca-certificates
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src

# Copy dependency manifests first to leverage Docker layer caching.
# If go.mod / go.sum haven't changed, `go mod download` is skipped.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source tree
COPY . .

# Accept the entrypoint path as a build argument so the same Dockerfile
# can be reused for order-service, payment-service, and notification-service.
ARG SERVICE_ENTRYPOINT=./cmd

# Build a statically-linked binary – no libc dependency in the final image.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build \
      -ldflags="-w -s" \
      -o /bin/service \
      ${SERVICE_ENTRYPOINT}

# =============================================================================
# Stage 2: Final image
# Uses a minimal "distroless" base so there is no shell, no package manager,
# and a dramatically reduced attack surface.
# =============================================================================
FROM gcr.io/distroless/static-debian12

# Copy timezone data and CA certs from the builder so HTTPS calls and
# time.LoadLocation() work correctly inside the container.
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the compiled binary
COPY --from=builder /bin/service /service

# Document the port the service listens on (informational; actual mapping
# is done in docker-compose.yml).
EXPOSE 8080

ENTRYPOINT ["/service"]
