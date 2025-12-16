#!/bin/bash

# 脚本：跨平台构建Go后端服务
# 支持构建多个平台的二进制文件

set -e  # 遇到错误立即退出

echo "开始跨平台构建Go后端服务..."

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

# 定义要构建的平台
PLATFORMS=("linux/amd64" "linux/arm64" "darwin/amd64" "darwin/arm64")

# 二进制文件名
BINARY_NAME="vibe-backend"

echo "开始跨平台编译..."

for platform in "${PLATFORMS[@]}"; do
    os=$(echo "$platform" | cut -d'/' -f1)
    arch=$(echo "$platform" | cut -d'/' -f2)

    echo "构建 $os/$arch..."

    # 设置环境变量并编译
    GOOS="$os" GOARCH="$arch" go build \
        -a \
        -installsuffix cgo \
        -ldflags "-w -s" \
        -o "bin/${BINARY_NAME}-${os}-${arch}" cmd/server/main.go

    echo "  ✅ $os/$arch 构建完成"
done

echo ""
echo "所有平台构建完成！"
echo "二进制文件已生成到 bin/ 目录："
ls -la "bin/${BINARY_NAME}"-* 2>/dev/null || echo "  无跨平台二进制文件"

# 也构建当前平台的默认版本
echo ""
CURRENT_OS=$(go env GOOS)
CURRENT_ARCH=$(go env GOARCH)
echo "构建当前平台 $CURRENT_OS/$CURRENT_ARCH 的默认版本..."
go build -ldflags "-w -s" -o "bin/$BINARY_NAME" cmd/server/main.go
echo "  ✅ 默认版本构建完成: bin/$BINARY_NAME"

echo ""
echo "构建完成！"
echo "要运行服务，请执行: ./bin/vibe-backend"