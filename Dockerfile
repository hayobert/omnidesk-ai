# 两阶段构建：builder 编译静态二进制，运行镜像只保留证书、poppler（文档解析）和 curl（健康检查）。
# builder 版本与 go.mod 中的 Go 基线保持一致
FROM m.daocloud.io/docker.io/library/golang:1.26-bookworm AS builder

WORKDIR /src

ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

# 先复制依赖清单，利用 Docker 层缓存
COPY go.mod ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 保证二进制可在 slim 基础镜像中直接运行
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/omnidesk-api ./cmd/api

FROM m.daocloud.io/docker.io/library/debian:bookworm-slim

WORKDIR /

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates poppler-utils curl \
    && update-ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 65532 --no-create-home appuser

COPY --from=builder /out/omnidesk-api /omnidesk-api

EXPOSE 8080

# 以非 root 用户运行
USER 65532:65532

ENTRYPOINT ["/omnidesk-api"]
