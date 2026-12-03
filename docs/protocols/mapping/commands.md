# commands.md — 指令映射（devices/command/{sn}/+ → 机器人 36xxxx/37xxxx）

> 版本 v0.1 ｜ M0 初稿 ｜ 状态标记遵循 agent.md §2；★ = UNVERIFIED 默认策略（agent.md §3.4/3.5）。
> 回执链路：机器人 `function|config|upgrade|map/post` → `devices/command/response/{msgid}`。

## 1. 通用约定

- 所有下行指令携带 `MsgID`（插件生成，见 §5）与 `Time`（站点时区格式化）；巡检类指令另带 `PCode`（`GENERAL_PCODE`，默认 0，UNVERIFIED）；
- **急停高优通道（硬性架构要求）**：`EmergencyStop/EmergencyStopRelease` 走独立优先级发送路径，绕过普通指令队列，端到端目标 ≤1s；
- 回执匹配以 `MsgID + Topic` 为主；回复 `CmdID` 与请求不一致（缺陷 #5 共 7 处）仅 WARN 不丢弃；
- 回执映射：`ErrorCode==0 → result=0`；非零 → `result=1, errcode="raw_<code>"`；`ts`=回执 `Time` 解析的 Unix 秒；`method`=原指令名。

## 2. 指令映射总表（我方 24 条）

| 平台指令（参数） | 目标 CmdID | Data 映射 | 状态 |
|---|---|---|---|
| MoveControl(direction, speed) | 371301 | `{angularVelocity, linearVelocity}`（rad/s、m/s）；direction 枚举→速度符号/横移换算表待定义 | ★UNVERIFIED |
| AutoNavigate(target_x/y/theta) | 361002（默认） | 需点位名：平台坐标经注册表反查最近点位；无匹配 → 降级 361012 `{X,Y: mm, Yaw: 0.001rad}`（z 忽略/平地） | ★UNVERIFIED（坐标体系 P0 澄清 B1/D1） |
| Relocate(x, y, theta) | 362004 | `{Mode:1 局部, X/Y: mm, Z: mm, Yaw: 0.001rad}`；全局重定位 `{Mode:0}` | ★UNVERIFIED |
| ReturnToCharge | 361008 | `{}` + PCode | ★UNVERIFIED |
| CancelReturn | 363001 | 中断任务（候选语义待确认，澄清 D5） | ★UNVERIFIED |
| EmergencyStop | 371304 | `{}`，高优通道 | 结构 UNVERIFIED / 时延目标 VERIFIED-待现场 |
| EmergencyStopRelease | 371305 | `{}`，高优通道 | 同上 |
| SetRobotMode(mode) | 371017 | Mode 折算反表（见 §3）；Mode=6/7 冲突防御 | ★UNVERIFIED |
| PauseTask(task_id) | 363004 | `{}` + PCode；注册表校验=当前任务，否则回执失败"非当前任务" | ★UNVERIFIED（多任务语义 D6） |
| ResumeTask(task_id) | 363005 | 同上 | ★UNVERIFIED |
| CancelTask(task_id) | 363006（默认；363001 区别待确认） | 同上 | ★UNVERIFIED |
| ExecuteTask(task_id) | 363003 | `MissionTime=当前时间` 立即执行；注册表取出该任务 MissionPointList/Speed/EndPosition/Recording | ★UNVERIFIED（D3） |
| CreateTask(任务定义) | 363003 | 注册表持久化 → 按 task 调度时间下发；MissionType/MissionTime 由任务定义折算（cron 支持 MissionType=5） | ★UNVERIFIED |
| UpdateTask(任务定义) | 371018 + 363003 | 串行：删旧（按 MissionName）→ 下发新；执行中任务先 363004/363006 | ★UNVERIFIED |
| DeleteTask(task_id) | 371018 | `{MissionName}`；执行中拒绝并回执失败 | ★UNVERIFIED |
| SelfCheck(scope, items) | 361007 | `{}`（参数机器人不支持，忽略并 DEBUG）；结果走 251007 事件 | ★UNVERIFIED |
| PushMap(map_id, map_url, map_type) | 111007 ∪ 361010 | 机制待澄清（MQTT 点位表 vs tar.bz2 文件 URL，澄清 D7）→ 一期默认：tar.bz2 走 361010{FileUrl,FileName,Type=13}；点位表经 111007 | BLOCKED |
| LiftControl(action, speed) | 377001/377002/377003 | 上升/下降/停止（speed 换算待定，澄清 D8） | ★UNVERIFIED |
| LightControl(action) | 371006 / 374001 / 374002 | action 枚举→指示灯/云台补光灯；**前后射灯无控制指令**（澄清 D9） | ★UNVERIFIED |
| PTZControl(direction, speed, zoom) | 374006 | 方向枚举→水平/垂直/变倍增量，角度 ×100 取整 | ★UNVERIFIED |
| StartMapping(map_name) | 362001 | `{Command:1, ConfigPath:"", MapName}`（二期范围） | ★UNVERIFIED |
| FinishMapping(map_name) | 362001 | `{Command:2, MapName}`（保存） | ★UNVERIFIED |
| SwitchMap(map_name) | 362003 | `{MapName, LoadMode:0}`（二期范围） | ★UNVERIFIED |
| RebootDevice(delay) | 371007 | `{}`；delay 参数机器人不支持 → 插件本地延时后发送并 DEBUG | ★UNVERIFIED |

## 3. Mode 9→5 折算表（robot_mode；下行反表用于 SetRobotMode）

| Mode | 机器人含义 | 平台 robot_mode | 备注 |
|---|---|---|---|
| 0 | 手动模式 | manual | — |
| 1 | 巡检模式 | auto | — |
| 2 | 充电模式 | charging | — |
| 3 | 扫图模式 | semi_auto | UNVERIFIED |
| 4 | 返航模式 | auto | UNVERIFIED |
| 5 | 灭火模式 | auto | 轮式不触发 |
| 6 | AI 跟随（轮式）/ 锁住（通用） | semi_auto | **文档冲突，实机核验** |
| 7 | 锁住模式 | error | UNVERIFIED |
| 8 | 建图模式 | semi_auto | UNVERIFIED |

下行反表：manual→0、auto→1、charging→2、semi_auto→1（默认巡检，WARN 提示不可逆映射）、error→7（锁住）。

## 4. robot_type ↔ DevType 对照（attributes 用）

| DevType | 含义 | robot_type |
|---|---|---|
| 11 | 自研轮式 | wheeled_inspection |
| 其他（0-10/20/21/30） | 轨道/四足/轮足/人形等 | 原样透传 + WARN（不强枚举拦截） |

## 5. MsgID 生成与追踪（插件侧）

- 下行 MsgID：`P<PCode><yyyyMMddHHmmss><3 位序号>`（如 `P020261203101530001`）；
- 平台 `devices/command/{sn}/+` 中 `+` 即平台侧 msgid → 存入追踪表 `(msgid → method, 发出时间, 重试次数)`；
- 回执按 MsgID 关联；**超时（默认 30s，UNVERIFIED）生成失败回执** `{result:1, errcode:"timeout", message:"设备未响应"}`；
- 任务类指令注册 task_id↔MissionName（持久化，重启恢复）。

## 6. 待转正清单

- [ ] 371301 direction/speed 平台参数枚举定义确认；
- [ ] 361002/361012 坐标体系实机核验（P0）；
- [ ] 363001 vs 363006 语义差异；363003 立即执行实机验证；
- [ ] 回执超时阈值标定；PCode 取值确认；
- [ ] 374006 方向枚举与速度单位（0.001rad/s?）。
