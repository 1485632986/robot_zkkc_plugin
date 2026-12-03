# robot_zkkc_plugin — 中科开创轮式巡检机器人协议适配插件

自研 Go 协议适配插件 + 自建 MQTT 服务端，把中科开创轮式巡检机器人（《机器人通用协议（轮式）V5.3》）接入我方巡检平台（《设备mqtt方式对接平台说明 261119》），绕开厂商巡检平台的收费对接。不修改机器人固件，不使用厂商平台付费 API。

## 必读文档（长程任务按此执行）

| 文件 | 作用 |
|---|---|
| [agent.md](agent.md) | **项目宪法**：架构前提、协议映射总约定（含 UNVERIFIED 默认策略）、开发红线、验证金字塔（L0-L4）、长程任务工作流 |
| [ROADMAP.md](ROADMAP.md) | 里程碑 M0-M5 与各自验收 DoD |
| [STATUS.md](STATUS.md) | 当前状态快照（每次交付后更新） |

## 目录速览

- `docs/protocols/raw/` — 3 份原始协议文档与全文提取基线（只读；**本地产物，不入库**）
- `docs/protocols/mapping/` — 版本化映射表（telemetry/attributes/events/commands）
- `docs/vendor/` `docs/runbooks/` — 厂商澄清清单/回执；部署验收清单与厂商交接单
- `deploy/broker/` — EMQX 5.x + MinIO 部署件（docker-compose / ACL 模板）
- `cmd/adapter/` — Go 插件入口；`plugin/{config,mqttbridge,mapper,media,task,contract}/` — 按职责分包
- `tools/mockrobot/` — 轮式机器人仿真器（M1 交付，L3 回归与急停压测用）

## 敏感数据政策

- **任何真实凭据（服务器密码、broker 账号、MinIO 密钥）不入库**：文件中一律使用 `<占位符>`，真实值走环境变量或部署时输入；
- **厂商专有协议文档（3 份 PDF/docx）与全文提取基线仅本地保留**：已列入 `.gitignore` 并改写历史移除，git 历史中不得出现；
- 文档中保留的内部地址（如 192.168.3.237）为本仓库约定范围；
- 服务器登录凭据线下保管；已在聊天/工单中明文出现过的密码应**及时轮换**。
