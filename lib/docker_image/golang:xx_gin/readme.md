# Go Gin Docker镜像

这是一个预装了Go和Gin框架的基础Docker镜像，用于快速构建Go Web应用。

## 说明

修改 `build.sh` 中的参数，直接 `./build.sh` 即可构建镜像。

## 参数配置

在 `build.sh` 中修改以下参数：
- `GOLANG_VERSION`：Golang版本，默认为1.23
- `DOCKER_IMAGE_NAME`：目标镜像名称
- `DOCKER_IMAGE_TAG`：目标镜像标签

## 预装组件

- Go 1.23
- Gin Web框架
- Swag工具 (用于API文档生成)

## 使用示例

在你的Go项目中，可以使用此镜像作为基础镜像：

```Dockerfile
FROM yc913344706/golang:1.23_gin

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o main .

CMD ["./main"]
```