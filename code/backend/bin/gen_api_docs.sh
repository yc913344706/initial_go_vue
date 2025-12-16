#!/bin/bash

# 脚本：生成API文档
# 当handler或其他API相关代码更新后，运行此脚本以更新Swagger文档

set -e  # 如果命令以非零状态退出，则立即退出

CURRENT_DIR="$(dirname $(realpath $0))"
WORKSPACE="$(dirname $(dirname $(dirname ${CURRENT_DIR})))"
. "${WORKSPACE}"/lib/log.sh

log "正在生成API文档..."

# 检查swag命令是否存在
if ! command -v swag &> /dev/null; then
    log "swag命令未找到，正在安装..."
    go install github.com/swaggo/swag/cmd/swag@v1.8.10
    if [ $? -ne 0 ]; then
        die "错误: 无法安装swag"
        exit 1
    fi
    ls $HOME/go/bin/swag && log "swag安装成功" || die "swag安装失败"
    export PATH=$HOME/go/bin:$PATH
fi

cd "$(dirname "$0")/../"

# 生成API文档
command -v swag &> /dev/null || die "swag命令未找到"
# 指定包含main函数的目录
swag init --dir . --output docs --parseDependency --parseInternal --parseDepth 100 --generalInfo cmd/server/main.go

log "API文档已生成完成！"
log "访问 http://localhost:8080/swagger/index.html 查看API文档"