# Go Rest Api Server Demo

使用 Go 语言构建一个简单的 RESTful API 服务器。

使用 Gin 框架和 GORM ORM 库，提供两个简单查询接口。

提供交叉编译（Windows to Linux）和 Dockerfile 支持。

## 使用方法

1. 修改数据库连接、数据库表与查询，`src/db/connector.go`
2. `go run main/main.go` 启动服务器，访问对应的端口以进行测试
3. `go build -o demo_api main/main.go` 编译为二进制文件，或使用 `build_linux.sh` 脚本进行交叉编译
4. `docker build -t demo_api -f Dockerfile .` 构建 Docker 镜像
5. `docker run -d -p 8999:8999 demo_api` 运行 Docker 容器