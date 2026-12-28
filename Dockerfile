# syntax=docker/dockerfile:1.7

FROM --platform=$BUILDPLATFORM node:22-alpine AS web-build
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/index.html web/tsconfig.json web/vite.config.ts ./
COPY web/src ./src
COPY web/public ./public
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS go-build
ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
COPY --from=web-build /src/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags="-s -w -X main.version=$VERSION" \
    -o /out/homeward ./cmd/homeward

FROM alpine:3.22 AS runtime
ARG VERSION=dev
LABEL org.opencontainers.image.title="Homeward" \
      org.opencontainers.image.description="Self-hosted Amazon Photos archiver" \
      org.opencontainers.image.source="https://github.com/sbolen/homeward" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="$VERSION"
RUN apk add --no-cache ca-certificates tzdata su-exec \
    && addgroup -S -g 1000 homeward \
    && adduser -S -D -H -u 1000 -G homeward homeward \
    && mkdir -p /config /photos \
    && chown -R homeward:homeward /config /photos
COPY --from=go-build /out/homeward /usr/local/bin/homeward
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod 0755 /usr/local/bin/docker-entrypoint.sh
ENV HOMEWARD_ADDR=0.0.0.0:8787 \
    HOMEWARD_DATA_DIR=/config \
    HOMEWARD_PHOTOS_DIR=/photos \
    HOMEWARD_AUTH_MODE=password \
    HOME=/config \
    TZ=UTC
EXPOSE 8787
VOLUME ["/config", "/photos"]
USER 1000:1000
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:8787/api/health || exit 1
ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/usr/local/bin/homeward"]
