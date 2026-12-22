# Build stage
FROM golang:1.27.4-trixie AS builder
ARG APP_VERSION=
ARG APP_COMMIT=
ARG BUILD_DATE=
ENV GOPATH /go
WORKDIR /go/src/headscale
RUN [ ! -f /etc/localtime ] && ln -s /usr/share/zoneinfo/$TZ /etc/localtime; 	\
    echo $TZ > /etc/timezone
RUN --mount=type=cache,target=/var/lib/apt/lists,sharing=locked \
    --mount=type=cache,target=/var/cache/apt,sharing=locked \
    set -eux; \
    apt update -y; \
    apt install -y --no-install-recommends build-essential
COPY go.mod go.sum /go/src/headscale/
RUN --mount=type=cache,target=/go/pkg/mod \
	--mount=type=cache,target=/root/.cache/go-build \
    set -eux; \
    go mod download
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
    
FROM debian:trixie-slim
RUN --mount=type=cache,target=/var/lib/apt/lists,sharing=locked \
    --mount=type=cache,target=/var/cache/apt,sharing=locked \
    set -eux; \
    apt update -y; \
    apt install -y --no-install-recommends ca-certificates curl; \
    apt-mark showmanual > /savedAptMark.txt
RUN set -eux;   \
    apt-mark auto '.*' > /dev/null ;	\
    apt-mark manual $(cat /savedAptMark.txt) > /dev/null; 	\
    apt-get purge -y --auto-remove -o APT::AutoRemove::RecommendsImportant=false;     \
    apt-get clean;     \
    apt-get autoclean;     \
    rm -rf /var/lib/apt/lists/*
RUN mkdir -p /var/lib/headscale /var/run/headscale
COPY --from=builder /go/bin/headscale /usr/local/bin/headscale
EXPOSE 8080/tcp 9090/tcp
ENTRYPOINT ["headscale"]
CMD ["serve"]