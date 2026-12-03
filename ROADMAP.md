# ROADMAP.md — 里程碑规划与交付路线图

## 一、项目最终成功标准（验收红线）
1. **稳定接入**：机器人直连自建 MQTT Broker，遥测数据连续 **30 分钟**无中断、无丢包漂移；
2. **弱网自愈**：模拟断网 **10 分钟**后，我方平台正确触发离线判定（LWT/超时），网络恢复后插件与机器人自动重连恢复；
3. **安全实时**：平台下发 `EmergencyStop` 至机器人执行软急停（`371304`），端到端延迟 **≤ 1 秒**；
4. **业务闭环**：平台下发单点巡检任务 → 机器人执行 → `253010` 结果 + HTTP 上传照片转存 MinIO → 平台可见可下载全闭环；
5. **完全去耦合**：整个运行周期内，厂商巡检平台**零参与**。

---

## 二、推荐仓库目录结构（M0 落地）

```text
.
├── agent.md                       # 项目宪法（最高规范）
├── ROADMAP.md                     # 本文件：里程碑与交付路线
├── STATUS.md                      # 实时状态、任务登记与三态账本
├── docs/
│   ├── protocols/
│   │   ├── raw/                   # 3 份原始协议文档（严禁修改）
│   │   └── mapping/               # 版本化映射表（telemetry/event/command/enums）
│   ├── vendor/                    # 给厂商的 45 条澄清清单、催办函与答复归档
│   └── runbooks/                  # Broker 部署指南、111001 切网手册、L4 安全检查单
├── deploy/
│   └── broker/                    # EMQX docker-compose.yml、ACL 规则模板、MinIO 配置
├── cmd/
│   └── adapter/                   # Go 协议适配插件主入口
├── plugin/
│   ├── config/                    # 配置加载（严禁硬编码凭据）
│   ├── mqttbridge/                # 双端 MQTT 客户端、重连、LWT、60s 心跳、急停高优队列
│   ├── mapper/                    # V5.3 ↔ 我方平台 双向编解码与映射模块
│   ├── media/                     # HTTP /csp/robot/image 接收端 + MinIO 上传 + 索引关联
│   ├── task/                      # 任务状态机与 MsgID 关联超时追踪
│   └── contract/                  # L2 Fixture 契约回放测试集与 fixtures/ 目录
└── tools/
    └── mockrobot/                 # 轮式机器人仿真器（用于 L3 集成回归与急停压测）
```

---

## 三、里程碑计划（M0 – M4）

### M0：仓库骨架、基础设施与协议映射基线（当前阶段｜零阻塞）
* **目标**：建立可持续 Vibe Coding 的规范底座、版本化映射表初稿与本地 Broker/MinIO 运行环境。
* **核心交付物**：
  * 根目录 `agent.md`、`ROADMAP.md`、`STATUS.md` 就绪；
  * 初始化 Go module（`go.mod`）及标准目录骨架；
  * `docs/protocols/mapping/` 初版映射表（覆盖遥测、属性、告警/事件、控制指令、9→5 模式折算表，显式标注 `VERIFIED/UNVERIFIED`）；
  * `deploy/broker/` 生产级 EMQX 5.x + MinIO `docker-compose.yml`、禁匿名配置、按设备前缀 ACL 模板、内网 `192.168.3.237` 部署验收清单与厂商接入交接单。
* **验收标准**：L0 通过；Docker 本地一键拉起 EMQX 与 MinIO，ACL 验证非授权前缀拒绝 pub/sub。

### M1：双端 MQTT 通信骨架、对时与 Mock 仿真器（零阻塞）
* **目标**：打通双向稳定连接引擎与本地仿真回归环境，为后续所有业务模块提供 L3 自动化测试基座。
* **核心交付物**：
  * 机器人侧 MQTT 客户端（`CleanSession=false`、`QoS=1`、指数退避重连、订阅 6 类 `/post` 主题）；
  * 平台侧 MQTT 客户端（`ClientID=设备编号`、60s 心跳、预置离线 LWT 遗嘱、断网重连状态恢复）；
  * `111005` 时钟同步本地闭环应答模块（`ntp/post → ntp/get`）；
  * `tools/mockrobot` 模拟器（支持周期发 `121001`、模拟断网、响应 `371304` 急停、模拟单点任务与 HTTP 传图）。
* **验收标准**：L0 + L1 + L3 通过；本地模拟断网恢复、60s 心跳与 LWT 触发准确无误。

### M2：上行全链路（遥测、属性、告警、结果与 HTTP 文件闭环）（按 UNVERIFIED 默认策略推进）
* **目标**：实现“看见、收告警、收结果”三大核心能力。
* **核心交付物**：
  * `121001 / 111002 / 371019` → `devices/telemetry` 与 `devices/attributes/{msgid}` 映射模块（含单位换算、9→5 模式折算、大小写容错）；
  * 告警与事件映射模块（`241005/241006` 急停、`241103/241029` 低电、`241301` 底盘 `SubCode` 拆分、`241101/241102` 充电、`253003~253006` 任务流转、`251007` 自检）→ `devices/event/{msgid}`；
  * HTTP `/csp/robot/image` 接收服务 + MinIO 转存 + 与 `253010` 跨通道关联回填 `sub_task_report.results[].data_url`。
* **验收标准**：L0 + L1（每个映射 ≥1 正例 + 1 反例 + 边界）+ L2（`_docmock_` 契约回放）+ L3（Mock 端到端图片转存与 `data_url` 可访问）。

### M3：下行控制、急停高优通道与巡检任务管理（按 UNVERIFIED 默认策略推进）
* **目标**：实现“控制、派活”两大核心能力，确保急停硬性 SLA 达标。
* **核心交付物**：
  * 平台 `devices/command/{设备编号}/+` → 机器人 `function/get` 全量 MVP 指令翻译器（手动控制、导航、急停/释放、返航/取消、模式切换、云台、补光灯、自检、重启）；
  * **急停独立抢占通道**（优先调度 `371304`，高负载消息洪峰下压测端到端延迟 ≤ 1s）；
  * `MsgID ↔ 平台 msgid` 并发安全追踪器与超时回执生成器（兼容回复 `CmdID` 印刷错，`ErrorCode` 非零统一 `raw_<code>`）；
  * 巡检任务全生命周期状态机（`CreateTask/UpdateTask/DeleteTask/ExecuteTask/PauseTask/ResumeTask/CancelTask`）。
* **验收标准**：L0 + L1 + L2 + L3 通过；在模拟高频遥测与大图上传并发压测下，`EmergencyStop` 端到端延迟稳定 < 300ms（留足现场网络余量）。

### M4：实机抓包转正、切换引导与现场 L4 验收（依赖厂商答复与真机）
* **目标**：消除 `UNVERIFIED` 项，完成真机入网与现场终验。
* **核心交付物**：
  * 收齐厂商 P0 17 条答复与连接七件套（含真实 `DevID`），先更新 `agent.md §3.5` 与 `docs/protocols/mapping/`；
  * 制定并移交 `111001` 切换 Broker 现场操作手册（含回滚方案）；
  * 录制真机全流程报文存入 `plugin/contract/fixtures/CmdID_realrobot_<日期>.json`，重跑 L2 契约回归并修正偏差；
  * 交付 L4 现场安全检查单与终验报告（30min 长稳、10min 断网、≤1s 急停、单点拍照闭环）。
* **验收标准**：所有 MVP 核心映射达到 `VERIFIED`；L4 现场验收项 100% 签字通过。

---

## 四、二期可选范围（暂不排期，厂商未答复不开工）
* 地图建图、算法包上传/下载（`111006/111007/362001~362006`）
* 固件 OTA 升级（`361003 / 251003`）
* 日志远程采集（`361005 / 251005`）
* 跨网 RTSP 实时视频流代理/推流（`CamRTSP1/2`）