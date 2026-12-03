# Headscale server container image
#
# Builds the headscale control server from source and runs it in a minimal
# Debian runtime. The image is compatible with the official headscale
# container usage: `docker run ... headscale serve` (or `command: serve` in
# docker-compose).
#
# Build:
#   docker build --build-arg APP_VERSION=$(git describe --tags --abbrev=0) \
#                --build-arg APP_COMMIT=$(git rev-parse --short HEAD) \
#                --build-arg BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ) -t headscale .
#
# Run (mount your config and data directory):
#   docker run --rm -it \
#     -v "$(pwd)/config:/etc/headscale:ro" \
#     -v "$(pwd)/lib:/var/lib/headscale" \
#     -p 127.0.0.1:8080:8080 \
#     -p 127.0.0.1:9090:9090 \
#     headscale serve

# Build stage
FROM golang:1.27.4-trixie AS builder

# Version metadata is injected via -ldflags into the hscontrol/types package.
# Pass these build args from the build command (see .github/workflows/deploy.yaml):
#   docker build --build-arg APP_VERSION=$(git describe --tags --abbrev=0) \
#                --build-arg APP_COMMIT=$(git rev-parse --short HEAD) \
#                --build-arg BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ) -t headscale .
# Empty values are left unset so the binary falls back to its defaults; the
# build date defaults to the image build time when not provided.
ARG APP_VERSION=
ARG APP_COMMIT=
ARG BUILD_DATE=
ENV GOPATH /go
WORKDIR /go/src/headscale

# Download dependencies first - only invalidated when go.mod/go.sum change

RUN [ ! -f /etc/localtime ] && ln -s /usr/share/zoneinfo/$TZ /etc/localtime; 	\
    echo $TZ > /etc/timezone
RUN --mount=type=cache,target=/var/lib/apt/lists,sharing=locked \
    --mount=type=cache,target=/var/cache/apt,sharing=locked \
    set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends build-essential

COPY go.mod go.sum /go/src/headscale/
RUN --mount=type=cache,target=/go/pkg/mod \
	--mount=type=cache,target=/root/.cache/go-build \
  set -eux; \
  go mod download

# Copy source and build
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -eux; \
    go test -gcflags="-e" -run=^$ ./...
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -eux; \
    CGO_ENABLED=1 \
    GOOS=linux \
    go build -buildmode=pie \
    -gcflags="-e" \
    -ldflags="-s -w \
      -X 'github.com/blackhiden/headscale/hscontrol/types.Version=${APP_VERSION}' \
      -X 'github.com/blackhiden/headscale/hscontrol/types.Commit=${APP_COMMIT}' \
      -X 'github.com/blackhiden/headscale/hscontrol/types.BuildDate=${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}'" \
    -o /go/bin/headscale ./cmd/headscale

# Runtime stage
FROM debian:trixie-slim

# ca-certificates is needed for outbound HTTPS (update checks, OIDC, ...)
RUN apt-get --update install --no-install-recommends --yes ca-certificates \
  && apt-get dist-clean

# Data and runtime directories used by the default configuration
RUN mkdir -p /var/lib/headscale /var/run/headscale

COPY --from=builder /go/bin/headscale /usr/local/bin/headscale

EXPOSE 8080/tcp 9090/tcp

ENTRYPOINT ["headscale"]
CMD ["serve"]