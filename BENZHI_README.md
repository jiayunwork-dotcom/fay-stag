# fay-stag：再入驻点热流（Fay–Riddell / Sutton–Graves）核算命令行工具

fay-stag 读入 JSON 算例（驻点半径 R、来流密度 ρ∞、来流速度 V∞ 与可选的静温/壁温/Lewis 数），核算滞止焓 h0 = h(T∞) + V∞²/2、壁焓 h_w、焓差驱动比与 Lewis 修正，并输出驻点热流 q_stag = 1.83e-4·√(ρ∞/R)·V∞³·(h0-h_w)/h0·F。

## 构建 / 运行 / 测试

```text
go build ./...
go run . heat example/leo-entry.json
go test ./...
```

其他子命令见项目 `README.md`：`coldwall`、`scaling`、`powers`、`profile`、`sweep`、`solveq`、`version`、`help`。算例文件可写 `-` 从 stdin 读取。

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
