# syntax=docker/dockerfile:1

FROM golang:1.27 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /usr/local/bin/laravel-go-google-cloud .

FROM debian:trixie-slim AS runtime

RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    apt-get update && apt-get install -y --no-install-recommends ca-certificates

RUN groupadd --system --gid 1001 appgroup && \
    useradd --system --uid 1001 --gid appgroup --create-home appuser && \
    mkdir -p /app && chown 1001:1001 /app

WORKDIR /app
COPY --link --from=builder --chown=1001:1001 /usr/local/bin/laravel-go-google-cloud /usr/local/bin/laravel-go-google-cloud

USER appuser

ENV APP_ENV=production \
    APP_DEBUG=false \
    PORT=8080
EXPOSE 8080

CMD ["sh", "-c", "exec laravel-go-google-cloud serve --host 0.0.0.0 --port ${PORT:-8080}"]
