FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/golang:1.22-alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/alpine:3.20
WORKDIR /app
COPY --from=builder /app/server /app/server
COPY .env.example /app/.env
RUN mkdir -p /app/uploads
EXPOSE 8080
ENTRYPOINT ["/app/server"]
