# Multi-stage build: static borgeous + Borg 1.4.x standalone binary.
# Build: docker build -t borgeous:latest .
#
# TODO: pin Borg release URL/checksums for amd64 and arm64.

FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w -X github.com/mike503/borgeous/internal/cli.Version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" \
  -o /out/borgeous ./cmd/borgeous

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl openssh-client \
  && rm -rf /var/lib/apt/lists/*
# Placeholder: install Borg 1.4.x standalone into /usr/local/bin/borg
COPY --from=build /out/borgeous /usr/local/bin/borgeous
ENV BORGEOUS_CONFIG=/config/config.yml
WORKDIR /config
ENTRYPOINT ["borgeous"]
CMD ["daemon"]
