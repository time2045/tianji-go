# 阶段 1：编译纯 Go 静态二进制
FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/fortune-master ./cmd/server

# 阶段 2：极简运行镜像（约 20MB）
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app
COPY --from=builder /out/fortune-master /app/fortune-master

RUN mkdir -p /app/data

ENV PORT=1901 \
    DB_PATH=/app/data/fortune.db

EXPOSE 1901

CMD ["/app/fortune-master"]
