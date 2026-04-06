ARG IMAGE_MIRROR=swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io

FROM ${IMAGE_MIRROR}/golang:1.22-alpine AS builder

ARG HTTP_PROXY
ARG HTTPS_PROXY
ARG http_proxy
ARG https_proxy

ENV HTTP_PROXY=${HTTP_PROXY}
ENV HTTPS_PROXY=${HTTPS_PROXY}
ENV http_proxy=${http_proxy}
ENV https_proxy=${https_proxy}

WORKDIR /app

RUN go env -w GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

FROM ${IMAGE_MIRROR}/ubuntu:22.04

WORKDIR /app

RUN apt-get update && apt-get install -y \
    mysql-server redis-server nginx curl \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /app/uploads /run/mysqld /var/lib/mysql /var/log/mysql

COPY --from=builder /app/server /app/server
COPY .env /app/.env
COPY .env.example /app/.env.example
COPY start.sh /app/start.sh
COPY my.cnf /etc/mysql/conf.d/my.cnf
COPY nginx.conf /etc/nginx/nginx.conf

RUN sed -i 's/\r$//' /app/start.sh \
    && chmod +x /app/start.sh \
    && chown -R root:root /app \
    && chown -R mysql:mysql /var/lib/mysql /run/mysqld /var/log/mysql

EXPOSE 8080 3306 6379 80

CMD ["/app/start.sh"]
