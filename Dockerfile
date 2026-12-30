FROM node:24-alpine AS ui-builder

WORKDIR /app/web
RUN corepack enable && corepack prepare pnpm@10.34.5 --activate
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web ./
RUN pnpm build

FROM golang:1.24-alpine AS go-builder

ARG VERSION=1.0.0
ARG COMMIT=docker
ARG BUILD_DATE=unknown

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/embed.go
COPY --from=ui-builder /app/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -tags headless \
    -ldflags="-s -w -X bridgemcp/internal/version.Version=${VERSION} -X bridgemcp/internal/version.Commit=${COMMIT} -X bridgemcp/internal/version.BuildDate=${BUILD_DATE}" \
    -o /out/bridgemcp ./cmd/bridgemcp

FROM alpine:3.21

RUN apk add --no-cache ca-certificates git ripgrep
COPY --from=go-builder /out/bridgemcp /usr/local/bin/bridgemcp

WORKDIR /workspace
EXPOSE 3847

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- "http://127.0.0.1:${MCP_PORT:-3847}/health" >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/usr/local/bin/bridgemcp", "--headless", "--no-open"]
