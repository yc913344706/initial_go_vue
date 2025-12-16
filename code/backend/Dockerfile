# 使用官方Golang镜像作为构建环境
FROM golang:1.21-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -o server cmd/server/main.go

# 使用轻量级基础镜像创建最终镜像
FROM alpine:latest

# 安装ca-certificates，用于HTTPS请求
RUN apk --no-cache add ca-certificates

# 设置工作目录
WORKDIR /root/

# 从builder镜像复制二进制文件
COPY --from=builder /app/server .

# 暴露端口
EXPOSE 8080

# 启动命令
CMD ["./server"]