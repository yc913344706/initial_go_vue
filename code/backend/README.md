# Vibe Backend

基于Gin框架的Go后端服务，提供RESTful API和自动生成的Swagger文档。

## 项目结构

```
backend/
├── cmd/
│   └── server/
│       └── main.go           # 应用入口
├── configs/                  # 配置文件
├── docs/                     # API文档和Swagger生成文件
├── handlers/                 # HTTP请求处理器
├── internal/                 # 内部包
├── middleware/               # 中间件
├── models/                   # 数据模型
├── routes/                   # 路由定义
├── services/                 # 业务逻辑
├── utils/                    # 工具函数
├── bin/                      # 可执行文件和脚本
├── .env.example             # 环境变量示例
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## 快速开始

### 1. 环境要求

- Go 1.18+
- (可选) Docker 和 Docker Compose

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置环境变量

复制 `.env.example` 文件为 `.env` 并根据需要修改配置：

```bash
cp .env.example .env
```

### 4. 运行服务

```bash
# 方式1: 使用Makefile直接运行
make run

# 方式2: 直接使用Go命令
go run cmd/server/main.go

# 方式3: 先构建再运行
make build
./bin/server
```

### 5. API文档

启动服务后，访问 `http://localhost:8080/swagger/index.html` 查看API文档。

## 开发

### 生成API文档

当更新API注释后，需要重新生成Swagger文档:

```bash
make docs
# 或者
./bin/gen_api_docs.sh
```

### 项目命令

```bash
make run     # 运行服务
make build   # 构建服务
make docs    # 生成API文档
make test    # 运行测试
make fmt     # 格式化代码
make serve   # 生成API文档并运行服务
make clean   # 清理构建产物
```

## API示例

- GET `/api/v1/hello` - Hello World示例

## 依赖

- [Gin](https://github.com/gin-gonic/gin) - Web框架
- [Swag](https://github.com/swaggo/swag) - API文档生成
- [Gin-Swagger](https://github.com/swaggo/gin-swagger) - Swagger UI中间件
- [godotenv](https://github.com/joho/godotenv) - 环境变量管理