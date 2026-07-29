FROM docker.1ms.run/golang:1.20.6-alpine3.18 as builder

ARG HTTP_PROXY
ARG HTTPS_PROXY

WORKDIR $GOPATH/src/github.com/feiyu563/PrometheusAlert

RUN apk update && \
    apk add --no-cache gcc g++ sqlite-libs make git

ENV GO111MODULE on

ENV GOPROXY https://goproxy.cn,direct

COPY . $GOPATH/src/github.com/feiyu563/PrometheusAlert

RUN if [ -n "$HTTP_PROXY" ]; then \
      export http_proxy=$HTTP_PROXY && \
      export https_proxy=$HTTPS_PROXY; \
    fi && \
    go build

# -----------------------------------------------------------------------------
FROM docker.1ms.run/alpine:3.18

LABEL maintainer="jikun.zhang"

RUN apk update && \
    apk add --no-cache tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone && \
	mkdir -p /app/logs && \
    apk add --no-cache sqlite-libs curl sqlite

WORKDIR /app

COPY --from=builder /go/src/github.com/feiyu563/PrometheusAlert/PrometheusAlert .

COPY db/PrometheusAlertDB.db /opt/PrometheusAlertDB.db

COPY conf/app-example.conf conf/app.conf

COPY db db

COPY static static

COPY views views

COPY docker-entrypoint.sh docker-entrypoint.sh

ENTRYPOINT [ "/bin/sh", "/app/docker-entrypoint.sh" ]
