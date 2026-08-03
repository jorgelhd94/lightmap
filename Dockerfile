# The UI is built first because the Go binary embeds whatever is in
# internal/ui/dist at compile time.
FROM node:24-alpine AS ui
WORKDIR /src
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml ./web/
RUN cd web && pnpm install --frozen-lockfile
COPY web ./web
RUN cd web && pnpm run build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui /src/internal/ui/dist ./internal/ui/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/lightmap ./cmd/lightmap

# The design doc specifies golang:alpine for the final stage because the code
# indexer type-checks with go/packages and needs the toolchain at runtime. That
# indexer is not part of this scope, so the plan viewer ships on plain alpine;
# switch the base image when the indexer lands.
FROM alpine:3.21
RUN adduser -D -u 10001 lightmap
WORKDIR /app
COPY --from=build /out/lightmap /usr/local/bin/lightmap

RUN mkdir -p /data && chown lightmap:lightmap /data
VOLUME /data
USER lightmap

ENV LIGHTMAP_DB=/data/lightmap.db \
    LIGHTMAP_PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- http://127.0.0.1:8080/api/health || exit 1

ENTRYPOINT ["lightmap"]
CMD ["serve"]
