# syntax=docker/dockerfile:1
# Build with --pull so both base images are refreshed: most CVE fixes arrive
# through them (Go stdlib, docker CLI/compose/buildx, Alpine packages).
#   docker buildx build --pull --platform linux/amd64,linux/arm64 -t ramizmohammad/dockup:<version> .

# Go 1.27: the Go standard library is compiled into the binary, so the
# toolchain version decides which stdlib CVEs ship with Dockup.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/dockup ./cmd/dockup

# docker:cli ships the docker CLI + compose and buildx plugins, which is what deployments run through.
FROM docker:cli
# apk upgrade pulls Alpine security fixes (openssl, musl, busybox, zlib, ...)
# released after the base image was built.
RUN apk upgrade --no-cache && apk add --no-cache git openssh-client ca-certificates tzdata
COPY --from=build /out/dockup /usr/local/bin/dockup
ENV DOCKUP_DATA=/var/lib/dockup \
    DOCKUP_ADDR=:8100
VOLUME ["/var/lib/dockup"]
EXPOSE 8100
HEALTHCHECK --interval=30s --timeout=3s --retries=3 CMD wget -qO- http://127.0.0.1:8100/healthz >/dev/null || exit 1
ENTRYPOINT ["dockup"]
CMD ["serve"]
