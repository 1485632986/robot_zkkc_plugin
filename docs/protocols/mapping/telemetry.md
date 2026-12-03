# telemetry.md — 实时状态映射（121001/121002 → devices/telemetry）

> 版本 v0.1 ｜ M0 初稿 ｜ 依据 `docs/protocols/raw/`《机器人通用协议（轮式）V5.3》2.3.6.3/2.3.6.4
> 状态标记遵循 agent.md §2 三态制；M0 阶段全部为 `UNVERIFIED`（文档推断），实机报文到达后逐行转正。
> 换算函数实现于 `plugin/mapper`（M2），本表为其验收依据。

## 1. 报文来源

| 源 | Topic | CmdID | 说明 |
|---|---|---|---|
| 周期上报 | /{pid}/{dev}/property/post | 121001 | "规定时间间隔"未定义（文档缺陷 #9）——在线超时窗默认 90s 可配（`GENERAL_ONLINE_TIMEOUT_SECONDS`） |
| 主动查询 | /{pid}/{dev}/property/get → post | 121002 | 回复字段与 121001 基本一致（Data 无 MissionID/MissionName/SubTaskCmd* 差异待实机比对） |

## 2. 字段映射（平台 devices/telemetry ← 121001）

| 平台字段 | 类型 | 机器人源字段（Data.*） | 换算 / 容错规则 | 状态 |
|---|---|---|---|---|
| battery_level | 小数 0-100 | Battery (int) | 原值浮点化，越界 [0,100] 截断并 WARN | UNVERIFIED |
| position_x | 米 | LocationX (float) | 轮式机型是否上报待确认（澄清 B1）；缺省时由 (Location 里程 mm + 111006 点位表) 插值合成 | UNVERIFIED |
| position_y | 米 | LocationY (float) | 同上 | UNVERIFIED |
| position_z | 米 | LocationZ (float) | 平地机器人按文档填 0；源缺失时填 0 | UNVERIFIED |
| position_theta | 弧度 | AngleYaw (float) | 参考系待确认（澄清 B1） | UNVERIFIED |
| orientation | 四元数 | 由 AngleYaw 合成 | qx=qy=0, qz=sin(θ/2), qw=cos(θ/2)（机器人协议无四元数字段，插件生成） | UNVERIFIED |
| current_map | 文本 | DogAlgorithmState.MapName | 缺省回退 FloorID 的字符串形式；轮式机型是否上报待确认 | UNVERIFIED |
| robot_mode | 枚举 | Mode (int 0-8) | 9→5 折算表见 commands.md §3（Mode=6/7 文档冲突显式标注） | UNVERIFIED |
| task_status | 枚举 | MissionState (int 0-4) | 0→idle 1→running 2→paused 3→completed 4→error | UNVERIFIED |
| localization_status | 枚举 | LocationServiceStatus (0-6) + IsLocation | 2→localized；4/6→lost；5→relocating；0/1/3→按 localized 处理并 DEBUG 日志；IsLocation 取值未定义（澄清 B4）原始值仅入调试日志 | UNVERIFIED |
| network_signal | 整数 dBm | —— 无源字段 | 置空 + 启动时 WARN（澄清 B5 待厂商补字段） | BLOCKED |
| cpu_usage / memory_usage / disk_usage | 小数 % | —— 无源字段 | 置空（澄清 B6） | BLOCKED |
| temperature_main | 小数 ℃ | SensorState.Temperature | ÷100.0；注意此为**环境温度**而非主控温度（澄清 B7 替代口径，标签注明） | UNVERIFIED |
| velocity_linear | m/s | LinearVelocity (float) | 范围 ±0.5 校验（文档定义），越界 WARN | UNVERIFIED |
| velocity_angular | rad/s | AngularVelocity (float) | 范围 ±1.0 校验 | UNVERIFIED |
| charging_status | 布尔 | Mode==2 ∨ 充电事件流状态 | 与 events.md 241101/241102 状态机合并判定 | UNVERIFIED |
| emergency_stop | 布尔 | SensorState.EmergencyStop ∨ SensorState.SoftEmergencyStop | 任一为 1 → true | UNVERIFIED |
| lift_height | 米 | ARMHeight (int mm) | ÷1000.0；轮式机型升降台语义待确认（澄清 B8） | UNVERIFIED |
| light_status | 布尔 | FrontLight ∨ BackLight ∨ (ColorLight>0) | 任一开启 → true | UNVERIFIED |
| ptz_angle | 度 | SensorState.X / SensorState.Y | ÷100.0（水平/垂直角） | UNVERIFIED |
| ptz_zoom | 倍 | SensorState.Z | ÷100.0 | UNVERIFIED |
| hardware_status[] | 数组 | ModuleState（MotorState/ARMState/PTZState/VoiceRegState/PartialDisCharge/VoiceRecordState/RecordingState/XiaZhuangComState/OperArmComState/AcousticSensorState） | 平铺字段映射为虚拟行：identifier=字段名小写、type 按语义归类（motor/arm/ptz/mainboard…）、status：0→online 非 0→error、fault_code=`raw_<code>`（错误码字典缺失，澄清 D2） | UNVERIFIED |
| task_status_report | 对象 | 253003~253006 事件 + MissionState 变化推导 | 携带 task_id（本地注册表查 MissionName）；变化触发规则待实机核验（澄清 B10） | UNVERIFIED |
| sub_task_report | 对象 | 253010 / 253006（PointData.SubPointList） | 结构映射见 mapping/results（M2 细化）；data_url 经 media 索引回填 | UNVERIFIED |

## 3. 插件侧生成字段

| 字段 | 规则 | 状态 |
|---|---|---|
| 报文时间戳 | 源报文 `Time` 字符串按 `Asia/Shanghai`（`GENERAL_TIMEZONE`）解析为 Unix 秒；兼容单/双位月日；解析失败回退插件当前时间并 WARN | UNVERIFIED |
| 设备标识 | 源 `DevID` 必须等于订阅主题中的 `{deviceNum}`，不一致时 WARN 并以主题为准 | UNVERIFIED |

## 4. 转发策略（M2 实现时确认）

- 121001 按机器人原生周期**原样转发**（插件不节流），缺失字段按上表置空；
- 121002 查询回复与周期报文同表复用，去重键 `(DevID, CmdID, MsgID)`；
- 连续 `GENERAL_ONLINE_TIMEOUT_SECONDS` 未收到 121001 → 判离线并上报告警事件（与 broker LWT 双保险）。

## 5. 待转正清单（实机报文到达时）

- [ ] 121001 真实周期值；LocationX/Y 轮式是否出现；
- [ ] Mode=6/7 实机取值；IsLocation 取值；DogAlgorithmState 轮式是否存在；
- [ ] ModuleState 非零错误码样例（喂给 ErrorCode 字典）；
- [ ] `Type vs TYPE` 大小写漂移容错验证（§3.2 缺陷 #10）。
