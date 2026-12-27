# syntax=docker/dockerfile:1.7
#
# Production image for the Orpheus *cloud server* (the `-tags server` build).
# The Wails desktop app is NOT built here — it ships from the Releases page.
#
# Unlike sensei (distroless/static), the runtime cannot be distroless because
# the server shells out to yt-dlp at request time (eurydice/tools). We bake the
# self-contained yt-dlp standalone binary into a slim Debian base and point the
# resolver at it via ORPHEUS_YTDLP so search works immediately, with no
# download-on-first-use from a datacenter IP.

# ---- Stage 1: build the lean guest web app (QR target) ----
FROM node:24-bookworm-slim AS guest-builder
WORKDIR /app
# vite's outDir is ../eurydice/guestweb/dist (relative to /app/guest), so the
# built bundle lands at /app/eurydice/guestweb/dist for the Go stage to embed.
COPY guest/package.json guest/package-lock.json ./guest/
RUN cd guest && npm ci
COPY shared/ ./shared/
COPY guest/. ./guest/
RUN cd guest && npm run build

# ---- Stage 2: build the Go server binary with the embedded guest dist ----
FROM golang:1.26-bookworm AS go-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Replace the committed placeholder dist with the freshly built guest bundle
# so go:embed (eurydice/guestweb) carries the real SPA.
RUN rm -rf eurydice/guestweb/dist && mkdir -p eurydice/guestweb/dist
COPY --from=guest-builder /app/eurydice/guestweb/dist/. eurydice/guestweb/dist/
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
      -tags server,production \
      -trimpath \
      -ldflags "-s -w -X 'github.com/caioeverest/orpheus/internal/buildinfo.Version=${VERSION}'" \
      -o /out/orpheus-server .

# ---- Stage 3: slim runtime with yt-dlp baked in ----
FROM debian:bookworm-slim AS runtime
# TARGETARCH is provided by BuildKit (amd64 on Heroku, arm64 on Apple Silicon).
# yt-dlp ships per-arch self-contained PyInstaller binaries; pick the matching
# one so the runtime image works natively on both.
ARG TARGETARCH
# ca-certificates: TLS to YouTube. ffmpeg: yt-dlp post-processing.
# The yt-dlp_linux* release assets bundle their own Python, so no system
# python3 is required.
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

# Point the tools resolver straight at the baked binary (skips the runtime
# self-heal download path in eurydice/tools).
ENV ORPHEUS_YTDLP=/usr/local/bin/yt-dlp \
    GIN_MODE=release

WORKDIR /app
COPY --from=go-builder /out/orpheus-server /app/orpheus-server

# Heroku injects $PORT; the server binds it (default 8080 locally).
EXPOSE 8080

# ENTRYPOINT is the binary so `heroku run migrator up` passes the subcommand
# tokens straight through. CMD provides the default web process command.
ENTRYPOINT ["/app/orpheus-server"]
CMD ["serve"]
