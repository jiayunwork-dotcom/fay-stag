# fay-stag：Go 再入驻点热流 Web 服务（Fay–Riddell + Sutton–Graves + 前端控制台）

输入头部半径 R、来流密度 ρ∞ 与速度 V∞（可选静温、壁温、Lewis 数），算出滞止焓、壁焓与驻点热流；半径以 √(1/R)、密度以 √ρ、速度以 V³ 进入。还可以沿指数或两层大气把 ρ(h) 与阻力衰减后的 V(h) 串成热脉冲，积分热载荷并落盘回放。交叉规则：R 加倍对流热流 /√2，辐射项按 R^1.07；峰值高度由阻力参数 k 决定、不随半径变。

## 构建 / 运行 / 测试

```text
go build ./...
./fay-stag -http :8080
curl -s http://127.0.0.1:8080/api/example
go run . heat example/leo-entry.json
go test ./...
```

## 评测镜像

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name fay-stag-b14 <image-name>:latest
curl -s http://127.0.0.1:$(docker port fay-stag-b14 8080 | cut -d: -f2)/api/example
docker rm -f fay-stag-b14
```
