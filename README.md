# fay-stag

fay-stag 核算再入驻点热流（Fay–Riddell / Sutton–Graves）。输入头部半径 R、来流密度 ρ∞、来流速度 V∞ 与可选静温、壁温、Lewis 数，后端给出滞止焓 h0 = h(T∞)+V∞²/2、壁焓 h_w，以及

```
q_stag = 1.83e-4 · √(ρ∞/R) · V∞³ · (h0−h_w)/h0 · F
```

半径以 √(1/R)、密度以 √ρ、速度以 V³ 进入。还可以沿指数大气把 ρ(h) 与阻力衰减后的 V(h) 串成一条热脉冲，积分热载荷。它不做航天器工单，也不做质量比预算。

## 用法

最直接的一条命令（LEO 再入量级，R=0.5 m、ρ∞=3e-6 kg/m³、V=7.8 km/s）：

```text
go run . heat example/leo-entry.json
```

打印 q_stag、h0、h_w 与焓差驱动比。其它入口：

```text
fay-stag heat / coldwall / scaling / powers / profile <算例.json>
fay-stag sweep <算例.json> <tLo> <tHi> <n>
fay-stag solveq <算例.json> <target> v|r
fay-stag -http :8080
fay-stag version / help
```

浏览器打开 http://localhost:8080 可改参数并打 `/api/heat`。容器默认拉起同一服务。

## 算例格式

`example/leo-entry.json` 可直接运行：

```json
{
  "name": "leo-entry",
  "radius_m": 0.5,
  "rho_inf": 3.0e-6,
  "velocity_ms": 7800.0,
  "t_inf_k": 220.0,
  "t_wall_k": 300.0,
  "lewis": 1.0
}
```

- `radius_m`、`rho_inf`、`velocity_ms` 必填且必须为正。
- 静温、壁温、Lewis 数可省略，缺省 300 K / 300 K / 1.0。

## 关键约定

- 焓差驱动 (h0−h_w)/h0 ∈ (0,1]；壁焓不低于滞止焓则报错，不给数。
- Lewis 修正 F = 1 + (Le^0.52 − 1)·ξ(Ts)；Le=1 时 F=1。
- 交叉规则：R 加倍 → q/√2；ρ 加倍 → q×√2；V 加倍 → q 约 8 倍。
- 热脉冲：同一弹道上热流峰值高度不随半径变；热载荷随 1/√R；沿弹道 dt∝1/V，载荷随速度大致按 V² 而不是 V³。
- 阻力参数 k 的解析峰值密度为 k/3，反解高度须与离散脉冲插值峰值对齐。
- 对流与辐射叠加：R 加倍时对流仍 /√2，辐射按 R^1.07，总热流不得再按单一幂次缩放。

## API

- `GET /health` 与 `GET /api/health` — 探活
- `GET /api/example` — 预置 LEO 算例
- `POST /api/heat` — 驻点热流（请求体即算例 JSON）
- `POST /api/pulse` — 指数大气热脉冲（峰值与热载荷）

非法参数返回 `{"error":"…"}` 与 400。

## 构建与测试

```text
go build ./...
go test ./...
go run . -http :8080
```

纯标准库，无第三方依赖，无 cgo。

## 许可

MIT，见 [LICENSE](./LICENSE)。
