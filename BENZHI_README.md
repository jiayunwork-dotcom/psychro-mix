# psychro-mix

psychro-mix 是湿空气状态与绝热混合核算内核：输入干球温度、气压与一种湿度（相对湿度 / 湿球 / 露点），
算出含湿量、比焓、比容、湿球、露点与相对湿度；再把两股气流按干空气质量流量绝热混合，
出口含湿量与比焓按干空气质量加权并反算出口温度与相对湿度。纯标准库，无网络依赖，无 cgo。

## 构建 / 运行 / 测试

```text
go build ./...                       # 编译
go run . -state example/summer.json # CLI：核算一个状态
go run . -mix   example/mix.json     # CLI：混合两股
go run . -http :8080                 # Web 控制台
go test ./...                        # 单元测试（units / sat / state / mix）
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
