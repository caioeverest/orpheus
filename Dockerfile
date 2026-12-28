# syntax=docker/dockerfile:1.7

FROM node:24-bookworm-slim AS eurydice-builder
WORKDIR /app
COPY eurydice/package.json eurydice/package-lock.json ./eurydice/
RUN cd eurydice && npm ci
COPY shared/ ./shared/
COPY eurydice/. ./eurydice/
RUN cd eurydice && npm run build

FROM golang:1.26-bookworm AS go-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main_server.go ./
COPY cmd/ cmd/
COPY server/ server/
COPY internal/ internal/
COPY migrations/ migrations/
COPY hades/ hades/
COPY eurydice/*.go eurydice/
COPY --from=eurydice-builder /app/eurydice/dist/ eurydice/dist/
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
      -tags server,production \
      -trimpath \
      -ldflags "-s -w -X 'github.com/caioeverest/orpheus/internal/buildinfo.Version=${VERSION}'" \
      -o /out/orpheus-server .

FROM debian:bookworm-slim AS runtime
ARG TARGETARCH
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates ffmpeg curl \
    && case "${TARGETARCH}" in \
         amd64) ytdlp_asset=yt-dlp_linux ;; \
         arm64) ytdlp_asset=yt-dlp_linux_aarch64 ;; \
         *)     ytdlp_asset=yt-dlp_linux ;; \
       esac \
    && curl -fsSL -o /usr/local/bin/yt-dlp \
         "https://github.com/yt-dlp/yt-dlp/releases/latest/download/${ytdlp_asset}" \
    && chmod +x /usr/local/bin/yt-dlp \
    && apt-get purge -y curl \
    && apt-get autoremove -y \
    && rm -rf /var/lib/apt/lists/*

ENV ORPHEUS_YTDLP=/usr/local/bin/yt-dlp \
    GIN_MODE=release

WORKDIR /app
COPY --from=go-builder /out/orpheus-server /app/orpheus-server

EXPOSE 8080

COPY --chmod=755 scripts/server-entrypoint.sh /app/
ENTRYPOINT ["/app/server-entrypoint.sh"]
