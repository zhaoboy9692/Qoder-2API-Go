FROM golang:1.22-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# 登录页版本号经 ldflags -X main.Version 注入（见 main.go Version 注释）。
# release.yml 的 build-docker 会传 tag 版本；本地 docker build 不传时回退 dev。
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -ldflags="-X main.Version=${VERSION}" -o qoder2api .

# The embedded UMID runtime-info helper is a glibc ELF; Debian avoids needing
# an Alpine gcompat layer for check-in. The Go binary itself is static.
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata libstdc++6 \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /build/qoder2api .
ENV QODER_HOST=0.0.0.0 \
    QODER_PORT=10081 \
    TZ=Asia/Shanghai
EXPOSE 10081
CMD ["./qoder2api"]
