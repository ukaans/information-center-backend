# 三阶段：deps（缓存依赖）→ builder（编译）→ runtime（仅二进制）
# 另提供 migrate target：用 golang-migrate 库编出的 cmd/migrate，同源同版本。

ARG GO_VERSION=1.22-alpine

# ---------------- deps ----------------
FROM golang:${GO_VERSION} AS deps
# 若无法直连 docker.io，可先 docker tag 本地镜像（见 docs/W1-structure.md 说明）
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-mod=mod \
    GOPROXY=https://goproxy.cn,https://mirrors.tencent.com/go,direct
COPY go.mod go.sum ./
RUN go mod download

# ---------------- builder ----------------
FROM deps AS builder
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

# ---------------- runtime ----------------
FROM alpine:3.20 AS server
# 不跑 apk：alpine 自带 busybox wget，健康检查直接用它，无需装包。
RUN adduser -D -u 10001 app
ENV TZ=UTC
USER app
WORKDIR /app
COPY --from=builder /out/server /app/server
EXPOSE 8080
# 用 exec 形式，让 SIGTERM 直接到达进程（shell 形式会被 sh 吞掉，优雅关闭失效）
ENTRYPOINT ["/app/server"]

# ---------------- migrate ----------------
# 自建迁移镜像（不再依赖 migrate/migrate 官方镜像）：
# 用 golang-migrate 库编译成 cmd/migrate，镜像与业务代码同源，版本一致。
FROM alpine:3.20 AS migrate
WORKDIR /app
COPY --from=builder /out/migrate /app/migrate
COPY migrations /migrations
ENTRYPOINT ["/app/migrate"]
CMD ["-path", "/migrations", "up"]
