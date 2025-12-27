ARG BASE_IMAGE=ubuntu:22.04
FROM ${BASE_IMAGE}

ENV DEBIAN_FRONTEND=noninteractive

RUN apt update
RUN apt install -y ca-certificates

# 配置dns服务器
# https://www.jianshu.com/p/a3cd2f4278a9
RUN bash -c 'echo "223.5.5.5 >> /etc/resolv.conf"'
RUN bash -c 'echo "119.29.29.29 >> /etc/resolv.conf"'

COPY root/etc/apt/sources.list /etc/apt/sources.list

# 安装基础包
RUN apt update
RUN apt install -y vim curl netcat git inetutils-ping telnet net-tools wget \
    build-essential

ARG GOLANG_VERSION=1.21.0

# 后续每个 RUN 前加
RUN cd /usr/src && \
    wget https://golang.google.cn/dl/go${GOLANG_VERSION}.linux-$(if [ $(uname -m) = "aarch64" ]; then echo "arm64"; else echo "amd64"; fi).tar.gz && \
    tar -C /usr/local -xzf go${GOLANG_VERSION}.linux-$(if [ $(uname -m) = "aarch64" ]; then echo "arm64"; else echo "amd64"; fi).tar.gz && \
    rm -f go${GOLANG_VERSION}.linux-$(if [ $(uname -m) = "aarch64" ]; then echo "arm64"; else echo "amd64"; fi).tar.gz

# 设置Go环境变量
ENV PATH=/usr/local/go/bin:$PATH
ENV GOPATH=/go
ENV GOROOT=/usr/local/go
RUN mkdir -p $GOPATH $GOPATH/src $GOPATH/bin $GOPATH/pkg

RUN bash -c 'echo "export PATH=/usr/local/go/bin:$PATH" >> /etc/bash.bashrc'
RUN bash -c 'echo "export GOPATH=/go" >> /etc/bash.bashrc'
RUN bash -c 'echo "export GOROOT=/usr/local/go" >> /etc/bash.bashrc'
RUN bash -c 'echo "go env -w GO111MODULE=on" >> /etc/bash.bashrc'
RUN bash -c 'echo "go env -w GOPROXY=https://mirrors.aliyun.com/goproxy/,direct" >> /etc/bash.bashrc'


# 时区
RUN apt-get install -y locales tzdata xfonts-wqy && \
    locale-gen zh_CN.UTF-8 && \
    update-locale LANG=zh_CN.UTF-8 LANGUAGE=zh_CN.UTF-8 LC_ALL=zh_CN.UTF-8 && \
    ln -fs /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    dpkg-reconfigure --frontend noninteractive tzdata
ENV LANG=zh_CN.UTF-8 LANGUAGE=zh_CN.UTF-8 LC_ALL=zh_CN.UTF-8

# 默认shell
RUN bash -c 'ln -sf /bin/bash /bin/sh'

# 清理缓存
RUN apt clean all
RUN find /var/lib/apt/lists -type f -delete && \
    find /var/cache -type f -delete && \
    rm -rf /var/lib/apt/lists/*
