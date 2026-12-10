FROM golang:1.25-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/hotgo .

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai
WORKDIR /app

COPY --from=builder /out/hotgo ./hotgo
COPY manifest/docker/entrypoint.sh ./entrypoint.sh
COPY manifest/config/config.example.yaml ./manifest/config/config.example.yaml
RUN chmod +x ./hotgo ./entrypoint.sh

# 运行时仅挂载私有配置；严禁将本地 config.yaml 或 hack/ 打入镜像：
# docker run -v /path/to/config.yaml:/app/manifest/config/config.yaml:ro firego
EXPOSE 8000
ENTRYPOINT ["/app/entrypoint.sh"]
