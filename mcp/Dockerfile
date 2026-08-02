FROM docker.1ms.run/golang:1.26-alpine AS builder

WORKDIR /go/src/github.com/feiyu563/PrometheusAlert

RUN apk add --no-cache gcc g++ sqlite-libs make git

ENV GO111MODULE=on
ENV GOPROXY=https://goproxy.cn,direct

COPY . .

RUN go build -o prometheus-alert-mcp ./mcp/

# -----------------------------------------------------------------------------
FROM docker.1ms.run/alpine:3.18

LABEL maintainer="jikun.zhang"
LABEL description="PrometheusAlert MCP Server - 让大模型用自然语言查询告警"

RUN apk add --no-cache tzdata sqlite-libs curl && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app

COPY --from=builder /go/src/github.com/feiyu563/PrometheusAlert/prometheus-alert-mcp .
COPY conf/app-example.conf conf/app.conf

# 默认 HTTP 模式（容器内无法使用 stdio）
ENV MCP_MODE=http
ENV MCP_ADDR=:9090
ENV MCP_CONF=conf/app.conf

EXPOSE 9090

ENTRYPOINT ["./prometheus-alert-mcp"]
