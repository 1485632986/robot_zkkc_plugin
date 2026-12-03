# STATUS.md — 项目实时状态、阻塞与三态账本

> 最后更新：2026-12-03（M0 交付：工程骨架 L0 通过、映射表 v0.1、Broker/MinIO 部署件与 runbooks；待服务器 L3）

---

## 一、总体进度看板

| 里程碑 | 状态 | 进度 | 说明 |
| :--- | :--- | :--- | :--- |
| 前期协议分析 | 已完成 | 100% | 已完成双端协议交叉核验、9+ 处缺陷定位与 45 条澄清清单（含 P0 17 条） |
| **M0：骨架、映射基线与 Broker 方案** | **进行中** | 85% | 宪法/骨架/配置模块(L0 PASS)/映射表 v0.1/deploy 部署件/runbooks 已交付；余 L3（192.168.3.237 上执行 ACL 正反向验证）+ git commit 门禁 |
| M1：双端 MQTT 骨架与 Mock 仿真器 | 未开始 | 0% | 依赖 M0 关单 |
| M2：上行映射与 HTTP 媒体闭环 | 未开始 | 0% | 依赖 M1（可按 UNVERIFIED 策略先行开发） |
| M3：下行控制、急停高优与任务管理 | 未开始 | 0% | 依赖 M1（可按 UNVERIFIED 策略先行开发） |
| M4：实机转正与现场 L4 验收 | 阻塞中 | 0% | 等待厂商 P0 17 条答复、真机 `DevID` 与 111001 切换引导通道 |

---

## 二、当前任务登记区（每次开工前必须填写）

* **当前负责里程碑 / 子任务**：`M0（执行中，本次代理交付）`
* **计划范围**：`[x] 初始化 Go 模块与目录骨架  [x] plugin/config 配置加载 + .env.example + 单测  [x] docs/protocols/mapping/ 四表 v0.1  [x] deploy/broker EMQX+MinIO 部署件与 ACL 模板  [x] docs/runbooks 部署验收清单+厂商交接单  [ ] L3（192.168.3.237 执行 runbook）  [x] git commit 门禁（c057e1f，项目所有者委托代理执行）`
* **涉及改动目录**：`cmd/adapter/、plugin/config/、docs/protocols/{raw,mapping}/、docs/{vendor,runbooks}/、deploy/broker/、tools/mockrobot/`
* **目标验证层级**：`L0（本机 PASS） / L3（命令已备，待服务器执行）`

---

## 三、阻塞项与高风险区

### 3.1 核心外部阻塞（`BLOCKED`）
1. **厂商 P0 17 条澄清项未回复**：核心涉及坐标/里程体系确认、完整 `ErrorCode` 字典、`ExecuteTask` 与 `363003` 立即执行语义、多任务排队/互斥语义、`Mode=6/7` 冲突确认、手控 `371301` vs `371030` 生效指令、以及机器人接入七件套信息。
2. **机器人出厂 `DevID` 未获取**：`deviceNum` 必须严格等于真实 `DevID`，未拿到前仅能以占位符开展 L0–L3 测试。
3. **首次切换 Broker 的 `111001` 引导通道未落地**：需要厂商配合或原 Broker 访问权限下发一次 `111001` 切换 `MQSerAddr/Port/User/Pwd` 与 `ImgUploadUrl`。
4. **测试服务器环境（`192.168.3.237`）待核验**：需确认 Docker/Compose 版本、端口 `1883/8083/8883` 及 HTTP 文件上传端口防火墙放行、MinIO 存储卷空间。

### 3.2 高风险技术点（开发时重点防御）
* **急停 SLA 风险**：平台下发急停若与大量遥测/属性消息共用阻塞队列，易突破 ≤1s 红线 → 必须在 M1/M3 设计独立高优通道。
* **HTTP 传图与 `253010` 乱序到达风险**：机器人可能先发 `253010` 后传完 HTTP 图片，或反之 → M2 必须做双序兼容与短窗聚合。
* **协议文档印刷错误导致解析失败**：至少 7 处回复/示例 `CmdID` 写错及大小写漂移（详见 `agent.md §3.2`） → 回执必须优先按 `MsgID + Topic` 关联。

---

## 四、协议与功能三态账本（VERIFIED / UNVERIFIED / BLOCKED）

### `VERIFIED`（已确认基线）
* 系统三部件边界：自建 MQTT Broker + Go 适配插件 + HTTP `/csp/robot/image` 转存 MinIO；
* 我方平台 5 主题协议契约（`devices/telemetry`、`attributes`、`event`、`command`、`command/response`）及 60s 心跳 + LWT 机制；
* 机器人切换 Broker 唯一途径为 `111001` 配置通用属性；
* 地图、OTA、日志、跨网 RTSP 实时视频明确划入二期，一期不开工。

### `UNVERIFIED`（按 `agent.md §3.3/3.4/3.5` 默认策略开发，待实机/厂商转正）
* `121001` 实时遥测上报周期与在线超时阈值（暂定 90s 可配）；
* 轮式坐标体系默认里程制 + 兼容 `LocationX/Y/AngleYaw`；
* `Mode` 9→5 折算表（尤其 `Mode=6/7` 冲突项）与 `RobotStatus / IsLocation` 枚举含义；
* 未知 `ErrorCode` 统一按 `raw_<code>` 透传；
* `Time` 字符串统一按 `Asia/Shanghai` 解析；
* 自动导航默认 `361002`（坐标降级 `361012`）、手动控制默认 `371301`（可配置切 `371030`）；
* `ExecuteTask`（`363003` 即时执行）、`UpdateTask`（`371018` + `363003`）、`CancelReturn`（`363001`）语义兼容假设；
* HTTP 传图 `Image` 字段路径格式与 `253010.PointData.SubPointList.ImageName` 的文件名匹配规则。

### `BLOCKED`（待外部输入解锁）
* 真实机器人 `DevID` 及首次接入七件套凭据（占位符替代，不入库）；
* 厂商 P0 17 条协议答复；
* 实机报文抓包 Fixture（`CmdID_realrobot_<日期>.json`）与 L4 现场验收。

---

## 五、验证记录日志

| 日期 | 里程碑/子任务 | 验证层级 | 执行命令 / 动作 | 结果 | 备注 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-03 | 基准文档初始化 | N/A | 创建 `agent.md`、`ROADMAP.md`、`STATUS.md` | PASS | 尚未产生 Go 代码，待 M0 开启 L0 |
| 2026-12-03 | 文档入库策略调整 | N/A | 厂商 3 份协议原文 + 3 份全文提取 txt 从仓库及 git 历史移除（orphan 重写 + 强推），`.gitignore` 锁定，仅本地保留 | PASS | 远程已强推新基线；本地文件与备份完好 |
| 2026-12-03 | M0·L0 | L0 | 便携 Go 1.23.4（.tools/go，阿里镜像）；`go vet ./...`=0 err、`go build ./...`=0 err、`go test ./plugin/config/...`=ok(6 用例) | PASS | cmd/adapter 与 plugin/config 无外部依赖 |
| 2026-12-03 | M0·L0(-race) | L0 | `go test -race ./plugin/config/...` → `go: -race requires cgo`（Windows 无 gcc） | UNVERIFIED | 在 192.168.3.237（Linux）装 Go 后复跑，或本机装 mingw 后复跑 |
| 2026-12-03 | M0·L3 预备 | L3 | docker-compose + acl.conf + 部署验收清单（含 ACL 正/反向 mosquitto 用例与 curl 引导命令）已备 | 待执行 | 本机无 Docker；在 192.168.3.237 按 runbook §1-§6 执行后回填结果 |