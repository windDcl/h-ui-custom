FROM node:20-alpine AS frontend-builder

WORKDIR /src/frontend

RUN corepack enable && corepack prepare pnpm@9.15.9 --activate

COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY frontend/ ./
RUN pnpm exec vite build --mode production

FROM golang:1.24-alpine AS backend-builder

WORKDIR /src

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=frontend-builder /src/frontend/dist ./frontend/dist

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG TARGETVARIANT=

RUN set -eux; \
    goarm=""; \
    if [ "$TARGETARCH" = "arm" ] && [ -n "$TARGETVARIANT" ]; then goarm="${TARGETVARIANT#v}"; fi; \
    CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" GOARM="$goarm" \
    go build -buildvcs=false -o /out/h-ui -trimpath -ldflags "-s -w"

FROM alpine:3.20

LABEL maintainer="jonssonyan <https://jonssonyan.com>"

WORKDIR /h-ui

ENV TZ=Asia/Shanghai
ENV GIN_MODE=release
ENV HUI_DATA=/h-ui/

RUN apk add --no-cache bash tzdata ca-certificates nftables openssl \
    && ln -snf /usr/share/zoneinfo/$TZ /etc/localtime \
    && echo $TZ > /etc/timezone

COPY --from=backend-builder /out/h-ui /h-ui/h-ui
COPY docker/entrypoint.sh /entrypoint.sh

RUN chmod +x /h-ui/h-ui /entrypoint.sh

EXPOSE 19867/tcp 443/udp

ENTRYPOINT ["/entrypoint.sh"]
CMD ["./h-ui", "-p", "19867"]
