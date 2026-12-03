# events.md — 事件与告警映射（24xxxx/25xxxx → devices/event/{msgid}）

> 版本 v0.1 ｜ M0 初稿 ｜ 状态标记遵循 agent.md §2；M0 全部 `UNVERIFIED`（文档推断）。
> 事件包格式：`{"method": "<事件名>", "params": {...}}`；插件补充 ts（Unix 秒）与 msgid（生成规则见 commands.md §5）。

## 1. 我方平台 13 种事件 ↔ 机器人 CmdID

| 平台事件 method | 机器人源 CmdID | params 映射 / 触发规则 | 状态 |
|---|---|---|---|
| DeviceRegistered | ——（无注册事件） | 插件合成：首次收到 121001/111002 时触发 | UNVERIFIED |
| BatteryLow | 241103（Data.Battery）/ 241029（附录1 同义） | params: battery_level | UNVERIFIED |
| LocalizationLost | 241301 SubCode 含 `01302`；或 LocationServiceStatus∈{4,6} 推导 | params: 定位状态原始值 | UNVERIFIED |
| EmergencyStopTriggered | SensorState.EmergencyStop/SoftEmergencyStop 上升沿；附录1 有 241005（按下）/241006（松开）但**正文无报文结构**（澄清 C3） | params: 触发源；出现 241005/241006 报文时按实际结构补正 | UNVERIFIED |
| TaskCompleted / TaskFailed | 253006（MissionErrorCode=0 → Completed；非 0 → Failed） | params: task_id(注册表)、duration、errcode=`raw_<code>`；MissionErrorCode 取值表待澄清（C7） | UNVERIFIED |
| TaskStatusChanged | 253003 开始 / 253004 暂停 / 253005 继续 / 253006 结束；121001 MissionState 变化兜底 | params: task_id、status | UNVERIFIED |
| CollisionDetected | —— 无碰撞事件（仅 SensorState.Obstacle 0/1/2） | 待厂商定义（澄清 C2）；现阶段由 Obstacle 变更仅入调试日志 | BLOCKED |
| ChargingStarted / ChargingCompleted | 241101 / 241102 | **防御**：241102 示例 CmdID 误写 241101（缺陷 #5）→ 回执/事件识别以 MsgID+Topic 为主，CmdID 不一致 WARN 不丢弃 | UNVERIFIED |
| MapSwitched | —— 轮式无明确完成通知（252002/252003/252005 为 ROS 段） | 待厂商确认轮式切图通知（澄清 C9） | BLOCKED |
| SystemAlarm | 附录1 全表（241001 发现障碍物带 Distance / 241004 / 241008 升级失败 / 241010 / 241011 / 241013 / 241016 未知指令 / 241021-241036 / 241042 / 241061 算法文件下载失败 / 241064 / 241068 / 241105 / 241107 / 241110 充电失败 / 241104 / 241202 / 241204 / 242016 / 247001-247004 / 247201 带子码） | params: alarm_code=`raw_<CmdID>`、sub_code（241301/247201 拆分）、告警等级映射待我方平台定义 | UNVERIFIED |
| SelfCheckResult | 251007（Data.ModuleState 字符串 `"[10:241001,10:241005,...]"`） | 解析规则：`<模块>:<错误码>` 逗号分隔 → 数组（澄清 C8）；模块数字→名称对照待澄清 | UNVERIFIED |
| SyncCompleted | ——（无源） | 插件合成：上线后 attributes 全量上报完成时触发 | UNVERIFIED |
| OTAProgress | 251003（仅"升级完成"，无进度事件） | params: version/md5/type；进度百分比无源（澄清 C5） | UNVERIFIED |

## 2. 我方 13 种事件之外的机器人通知（处理策略）

| CmdID | 事件 | 处理策略 |
|---|---|---|
| 251002 | 地图 ID 定点移动完成 | 落 TaskStatusChanged（导航类子状态）+ DEBUG 日志 |
| 251008 | 一键返航完成 | 落 TaskStatusChanged（返航完成） |
| 254001 | 拍照完成（FileUrl/FilePath/Type/Camera） | 触发 media 索引登记 → 不单独进 event，供 sub_task_report 回填 |
| 254002 | 测温完成（Type/X/Y/W/H/Max/Min/Avg） | 落 sub_task_report.results（number 类） |
| 254003 | 温度矩阵完成（FileName/Type） | 文件联动（media 索引） |
| 254004 | 设置云台角度完成 | DEBUG 日志 |
| 254005 | 录像文件上传完成（RecordingType/FileIndex/FileName/Type） | 文件联动 |
| 257301 | 声成像采集完成（FileName/Type=15） | 文件联动 |
| 257001 / 257201 | 机械臂/作业臂到位 | DEBUG 日志 |
| 253002 / 253009 / 253010 | 定点作业完成 / 单点巡检开始 / 完成 | sub_task_report 主链路（M2） |
| 253008 | 姿态恢复完成 | DEBUG 日志 |
| 251005 | 日志采集完成 | 一期不实现（范围红线） |
| 251006 | 配置生效完成 | 触发 attributes 重发 |
| 251101 | 防火门控制完成（FireDoorID/Action） | DEBUG 日志（轮式如配防火门） |
| 251011/251012、252001-252007、251320/251321 | 建图/算法地图/行人跟随 | 二期（范围红线） |

## 3. 告警等级与 alert_status（待澄清）

- 我方平台告警等级枚举未定义（errcode/alert_status 取值缺失）→ 插件暂按：附录1 全部 24xxxx → `SystemAlarm`，`alarm_code=raw_<CmdID>`，等级=空；
- sub_task_report.alert_status：默认 0；待澄清 E3 的推导规则（TempMax 超阈值/PDC 异常）。

## 4. 待转正清单

- [ ] 241005/241006 报文结构（正文缺失，澄清 C3）；
- [ ] 241102 实机 CmdID（验证印刷错误防御）；
- [ ] 251007 ModuleState 真实样例 → 固化解析规则；
- [ ] MissionErrorCode 非零样例 → 错误码字典；
- [ ] 我方平台告警等级映射表确认。
