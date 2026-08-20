# psychro-mix

psychro-mix 计算湿空气状态与两股气流的绝热混合。给定干球温度、气压和一种湿度描述（相对湿度、湿球温度或露点温度三选一），后端算出含湿量 W、比焓 h、比容 v、湿球温度 Twb、露点温度 Tdew 与相对湿度 φ；再把两股气流按干空气质量流量混合，出口的含湿量与比焓分别按干空气质量加权，并据此反算出口温度与相对湿度。这是湿空气热力内核，不是气象大屏，也不是间壁换热器。

- 输入：`/api/state` 接收干球 + 气压 + 一种湿度；`/api/mix` 接收两股流量与状态。示例见 `example/summer.json`。
- 输出：状态给出 W / h / v / Twb / Tdew / φ；混合给出 Tm / Wm / hm / φm。
- 边界：T、P 非正，φ 不在 [0,1]，湿球高于干球，或饱和汽压达到/超过气压（沸腾）——均返回「超出湿空气模型」错误，不会返回假数值或 panic。
- 明确不做：气象看板或体能打卡产品；不把 ASHRAE 图表当作计算；间壁换热 UA/NTU 由 hx-rating 负责，本仓只算湿空气状态与混合。

## 钉死的物理约定

### 饱和水汽压：Magnus–Tetens（钉死为默认）
本仓统一使用 Magnus–Tetens（Tetens，过冷水/液态水）关联式，单位与系数如下：

```
Psat(T) = C · exp( A·T / (T + B) )     单位：kPa，T 单位：°C
A = 17.27
B = 237.3   (°C)
C = 0.61078  (kPa，即 0°C 处的饱和水汽压)
```

Goff–Gratch 关联式也一并实现（`internal/sat/goff.go`）仅作对照参考，默认公式永远只走 Magnus。所有子系统都调用 `sat.Psat`，要换公式只改一处。

### 气体常数与单位（全部集中在 `internal/units`）
- 温度：输入用 °C；开尔文 = °C + 273.15。
- 压力：kPa；标准大气压 101.325 kPa。
- 干空气比气体常数 Rda = 0.287 kJ/(kg·K)；水蒸气 Rv = 0.4615 kJ/(kg·K)。
- 系数 ε = Rda/Rv ≈ 0.62198，用于含湿量 `W = ε·pv / (P − pv)`。
- 比焓（每千克干空气）`h = 1.006·T + W·(2501 + 1.86·T)` kJ/kg_da，参考态为 0°C 的干空气与液态水。
- 比容 `v = Rda·(T+273.15)·(1 + (Rv/Rda)·W) / P` m³/kg_da。

### 符号与计算约定
- 含湿量反算露点：`Psat(Tdew) = pv = W·P/(ε + W)`（道尔顿分压，x_v·P），用 Magnus 的解析反函数求 Tdew。
- 湿球温度：采用 Carrier（简化能量平衡）关系，给定 (T, W, P) 后在 [Tdew, T] 区间内二分求根；输入为湿球时则正向求 W。湿球介于露点与干球之间（饱和时三者重合）。
- 混合：绝热混合按干空气质量流量加权，`Wm = (m1·W1 + m2·W2)/(m1+m2)`、`hm = (m1·h1 + m2·h2)/(m1+m2)`，再由 hm 反算 Tm，最后由 (Tm, Wm, P) 反算 φm；**不使用温度算术平均代替焓加权**。一股流量为 0 时出口等于另一股；两股气压必须相同（本仓不闪蒸降压）。

## 构建 / 运行 / 测试

```text
go build ./...                       # 编译（纯标准库）
go test ./...                        # 单元测试（units / sat / state / mix 四个包）
go run . -state example/summer.json  # CLI：核算一个状态并打印
go run . -mix   example/mix.json     # CLI：混合两股并打印
go run . -http :8080                 # Web 控制台：http://localhost:8080
```

## Web 界面

`/` 提供静态页面：点「加载示例」拉取内置 `example/summer.json`，点「计算状态」调用 `POST /api/state` 并列出 W/h/v/Twb/Tdew/φ 表格；再填第二股点「混合 A + B」调用 `POST /api/mix`，展示出口 Tm/Wm/hm/φm；下方 SVG 把 A、B、混合点按接口返回的 (T, W) 坐标画在 T–W 示意轴上，无任何写死的焓湿图数据。

## 命令行

```text
go run . -state <file.json>     # 输入为 state.Input（t / p / humidity）
go run . -mix   <file.json>     # 输入为 mix.MixIn（a / b 两个 StreamIn）
```
