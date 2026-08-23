# fay-stag

fay-stag 是一个再入驻点热流（Fay–Riddell）核算命令行工具。用户以 JSON 给出驻点/头部半径 R、来流密度 ρ∞、来流速度 V∞ 与可选的来流静温、壁温、Lewis 数，工具核算滞止焓 h0 = h(T∞) + V∞²/2、壁焓 h_w = h(Tw)，并按 Sutton–Graves 冷壁折叠式与焓差驱动输出驻点热流 q_stag = 1.83e-4·√(ρ∞/R)·V∞³·(h0-h_w)/h0·F，其中 F 是 Lewis 数解离焓修正因子。它处理的是再入气动热内核：半径以 √(1/R)、密度以 √ρ、速度以 V³ 进入热流；半径加倍热流变为 1/√2，速度加倍热流约 8 倍量级。工具不做航天器工单，也不做质量比/推力类预算。

## 用法

```text
go run . heat example/leo-entry.json
```

`heat` 打印驻点热流 q、滞止焓 h0、壁焓 h_w、来流密度 ρ∞、驻点半径 R 以及推导用的焓差驱动比、滞止温度与 Lewis 修正。其它子命令：

```text
fay-stag coldwall <算例.json>             冷壁热流分解（冷壁/焓差/Lewis 三段）
fay-stag scaling <算例.json>              交叉规则自查（R×2 / ρ×2 / V×2 对 q 的比值）
fay-stag powers <算例.json>               局部幂次核验（R^-0.5、ρ^0.5、V³）
fay-stag profile <算例.json>              无量纲参数（Mach / Re / St / 热流系数）
fay-stag sweep <算例.json> <tLo> <tHi> <n> 壁温对热流的影响扫描
fay-stag solveq <算例.json> <target> v|r  求达到目标热流 q_stag 所需的 V 或 R
fay-stag version / help
```

算例文件路径写 `-` 时从 stdin 读取：

```text
cat example/leo-entry.json | fay-stag heat -
```

### 算例格式

`example/leo-entry.json` 是预置的低地球轨道再入算例（头部半径 0.5 m、80~90 km 高空来流密度 3e-6 kg/m³、再入速度 7.8 km/s），可直接运行：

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

- `name`、`t_inf_k`、`t_wall_k`、`lewis` 可选；静温与壁温缺省 300 K，Lewis 数缺省 1.0。
- `radius_m`、`rho_inf`、`velocity_ms` 为必填，单位分别是米、kg/m³、m/s，都必须严格为正。

## 关键约定

- 平衡空气按分段比热 Cp(T) 描述，比焓 h(T) 为 Cp 对温度的积分；滞止焓 h0 = h(T∞) + V²/2，壁焓 h_w = h(Tw)。
- 焓差驱动比 (h0-h_w)/h0 ∈ (0,1]：壁温升高 → 壁焓上升 → 驱动比下降 → 热流下降；壁焓不低于滞止焓（冷却无驱动）直接报错。
- Lewis 修正 F = 1 + (Le^0.52 - 1)·ξ(Ts)，Le=1 时恒为 1；ξ 为滞止温度处的平衡空气解离焓分数。
- 自由流动能通量 ½ρV³ 只作量级参考（`coldwall`、`profile` 中展示），不含半径，不能当驻点热流用。
- 交叉规则：R 加倍 → q/√2；ρ 加倍 → q×√2；V 加倍 → q 落在大约 8 倍的幂次区间内。`scaling`、`powers` 子命令可自查。

## 失败行为

半径/密度/速度非正、JSON 非法、文件不存在、壁焓不低于滞止焓（冷却无驱动）、`solveq` 目标超出可达范围或迭代不收敛——一律向 stderr 输出错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . heat example/leo-entry.json
```

## 目录

- `internal/air/` — 平衡空气热物性：比热表、比焓/温度互查、解离焓分数、音速与 Sutherland 粘度
- `internal/input/` — 算例模型、JSON 解析、文件/stdin 加载与物理校验
- `internal/stag/` — 驻点热流内核：冷壁热流、焓差驱动、Lewis 修正、无量纲参数、交叉规则与迭代求解
- `internal/report/` — 各子命令的纯文本报表
- `example/` — 离线小算例
