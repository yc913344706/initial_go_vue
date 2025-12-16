# Makefile for Vibe Backend Project

# 生成API文档
.PHONY: docs
docs:
	bin/gen_api_docs.sh

# 安装依赖
.PHONY: deps
deps:
	go mod tidy

# 构建应用 (当前平台)
.PHONY: build
build: deps
	go build -ldflags "-w -s" -o bin/vibe-backend cmd/server/main.go

# 构建应用 (跨平台)
.PHONY: build-all
build-all: deps
	bin/build_cross_platform.sh

# 运行应用
.PHONY: run
run: build
	./bin/vibe-backend

# 开发模式运行 (需要安装 air: go install github.com/cosmtrek/air@latest)
.PHONY: dev
dev:
	air

# 测试
.PHONY: test
test:
	go test ./...

# 格式化代码
.PHONY: fmt
fmt:
	go fmt ./...

# 运行并生成最新API文档
.PHONY: serve
serve: docs build
	./bin/vibe-backend

# 清理构建产物
.PHONY: clean
clean:
	rm -f bin/vibe-backend
	rm -f bin/vibe-backend-*

# 交互式构建（让用户选择平台）
.PHONY: build-interactive
build-interactive:
	@echo "请选择构建平台:"
	@echo "1) 当前平台"
	@echo "2) 跨平台 (所有支持的平台)"
	@read -p "请输入选择 (1 or 2): " choice; \
	case "$$choice" in \
		1) make build;; \
		2) make build-all;; \
		*) echo "无效选择"; exit 1;; \
	esac