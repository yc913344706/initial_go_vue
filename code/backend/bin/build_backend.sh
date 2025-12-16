#!/bin/bash

# 脚本：构建和打包Go后端服务
# 用于生成编译后的可执行文件

set -e  # 遇到错误立即退出

echo "开始构建Go后端服务..."

# 获取脚本所在目录的上级目录（项目根目录）
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# 进入项目根目录
cd "$PROJECT_ROOT"

# 生成API文档（如果swag命令可用）
if command -v swag &> /dev/null; then
    echo "生成API文档..."
    ./bin/gen_api_docs.sh
else
    echo "警告: swag命令未找到，跳过API文档生成"
    echo "如需生成API文档，请先安装swag: go install github.com/swaggo/swag/cmd/swag@latest"
fi

# 下载依赖
echo "下载项目依赖..."
go mod tidy

# 检测操作系统架构
OS=$(go env GOOS)
ARCH=$(go env GOARCH)

echo "检测到操作系统: $OS, 架构: $ARCH"

# 编译Go程序
BINARY_NAME="vibe-backend"

echo "开始编译 $BINARY_NAME..."
go build -ldflags "-w -s" -o "bin/$BINARY_NAME" cmd/server/main.go

echo "构建完成！"
echo "二进制文件位置: bin/$BINARY_NAME"
echo "文件信息:"
ls -la "bin/$BINARY_NAME"

echo ""
echo "要运行服务，请执行: ./bin/vibe-backend"
echo "或者使用: make run"