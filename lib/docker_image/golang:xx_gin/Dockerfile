ARG BASE_IMAGE=yc913344706/ubuntu:22.04_golang1.23
FROM ${BASE_IMAGE}

ENV DEBIAN_FRONTEND=noninteractive

# 安装基础依赖
RUN apt update && apt install -y curl wget git

ENV GOPROXY=https://goproxy.cn,https://goproxy.io,https://mirrors.aliyun.com/goproxy,direct
COPY root/go.mod /tmp/go.mod

# 创建一个临时项目来下载Go依赖
RUN mkdir -p /tmp/gotmp && cd /tmp/gotmp && \
    cp /tmp/go.mod . && \
    go mod download && \
    rm -rf /tmp/gotmp

# 创建应用目录
WORKDIR /app

# 清理缓存
RUN apt clean all
RUN find /var/lib/apt/lists -type f -delete && \
    find /var/cache -type f -delete && \
    rm -rf /var/lib/apt/lists/*
