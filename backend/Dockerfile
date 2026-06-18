# syntax=docker/dockerfile:1

# ---- Build stage ----------------------------------------------------------
FROM golang:1.25-bookworm AS build
WORKDIR /src

# Cache module downloads.
COPY go.mod go.sum ./
RUN go mod download

# Build a static binary. SQLite (modernc) and pgx are pure Go, so CGO is off.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/app .

# ---- Runtime stage --------------------------------------------------------
# Chromium provides HarfBuzz-quality complex-script shaping for Kannada/Hindi.
# The Noto Indic fonts are embedded in the Go binary, so no font packages are
# required at runtime — only the browser and certificates.
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        chromium \
        ca-certificates \
        fonts-liberation \
        tzdata \
    && rm -rf /var/lib/apt/lists/*

ENV CHROME_PATH=/usr/bin/chromium \
    APP_ENV=release \
    GIN_MODE=release \
    PORT=8080

WORKDIR /app
COPY --from=build /out/app /app/app

# Run as an unprivileged user; the renderer launches Chromium with --no-sandbox.
RUN useradd --system --create-home --uid 10001 appuser \
    && mkdir -p /home/appuser/.cache && chown -R appuser:appuser /home/appuser
USER appuser

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD ["/bin/sh", "-c", "wget -qO- http://127.0.0.1:${PORT}/ping || exit 1"]

ENTRYPOINT ["/app/app"]
