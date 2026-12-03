# attributes.md — 基本信息映射（111002/111006/371019 → devices/attributes/{msgid}）

> 版本 v0.1 ｜ M0 初稿 ｜ 状态标记遵循 agent.md §2；M0 全部 `UNVERIFIED`（文档推断）。

## 1. 报文来源与触发

| 源 | Topic | CmdID | 触发时机 |
|---|---|---|---|
| 读取通用属性回复 | /{pid}/{dev}/config/post | 111002 | 插件在机器人上线后**主动查询一次**（Basic/Network/Platform 三组，仅取映射所需字段；Network 组的 MQSer*/CamPwd 等敏感值**不得透传**到平台） |
| 地图上传回复 | /{pid}/{dev}/map/post | 111006 | 地图清单变化时触发 attributes 重发 |
| 查询巡检计划回复 | /{pid}/{dev}/function/post | 371019 | 任务清单变化（下发/删除/执行完成）时触发重查 |

## 2. 字段映射（平台 devices/attributes ← 111002 等）

| 平台字段 | 类型 | 机器人源字段 | 换算 / 容错规则 | 状态 |
|---|---|---|---|---|
| robot_type | 文本 | Data.Basic.DevType | 11→`wheeled_inspection`（反表见 commands.md §4）；其余值原样透传 + WARN（文档缺陷 #2：示例 DevType=3 与正文 11 冲突，不强枚举拦截） | UNVERIFIED |
| robot_sn | 文本 | DevID（报文顶层） | 必须等于主题 {deviceNum}，不一致 WARN | UNVERIFIED |
| robot_model | 文本 | Data.Basic.SKU | ProductID(如 "146") vs SKU(如 "LR100") 何者为型号待确认（澄清 B11）；暂取 SKU | UNVERIFIED |
| manufacturer | 文本 | —— 无源 | 取插件配置常量（默认 "中科开创"），不透传 | UNVERIFIED |
| firmware_version | 文本 | Data.Version（ARM 上位机） | 原样 | UNVERIFIED |
| software_version | 文本 | Data.MCUVersion / MCU2Version | 暂拼接 `MCUVersion`；双 MCU 是否都报待确认（澄清 B12） | UNVERIFIED |
| max_speed | 小数 m/s | Data.Basic.DefaultSpeed (mm/s) | 文档无"最大速度"字段，暂用默认速度 ÷1000.0 并标注口径（澄清 B13） | UNVERIFIED |
| max_payload | 小数 kg | —— 无源 | 置空 | BLOCKED |
| battery_capacity | 整数 mAh | —— 无源 | 置空 | BLOCKED |
| sensor_list | 数组 | —— 无清单结构 | 机型固定清单（插件配置/常量表）；SensorState 散项仅作旁证 | UNVERIFIED |
| camera_list | 数组 | CamRTSP1/2 + CamCh1/2 分辨率 | 两路：可见光(1920×1080)/红外(640×512)；型号无源 → 配置常量 | UNVERIFIED |
| map_list[] | 数组 | 111006/111007 回复 | map_id=MapID、map_name=MapName、map_version=UpdateTime、map_type=未定（机器人仅"点位表+底图+tar.bz2"，与我方 pointcloud/gaussian/bim 对应关系待澄清 B17）、map_url=MapPic 或 361010 FileUrl（待定）、map_size/coordinate 无源置空、created_time=UpdateTime | BLOCKED |
| video_streams | 数组 | Data.SensorState.CamRTSP1 / CamRTSP2 | 原样填入并标注"内网地址，跨网不可达"（澄清 B16；实时视频二期） | BLOCKED |
| task_list[] | 数组 | 371019 回复 Data.MissionList[] | 见下表 | UNVERIFIED |

### task_list / sub_tasks 映射（← 371019 + 111006 点位表关联）

| 平台字段 | 机器人源 | 规则 | 状态 |
|---|---|---|---|
| task_id / task_name | MissionName | 两者暂同源（注册表后续分配平台侧 task_id） | UNVERIFIED |
| task_type | MissionType (0-5) | 0常规/1按日/2按周/3按月/4闹钟/5cron → 平台枚举对照待定义（澄清 B19） | UNVERIFIED |
| status | 当前 MissionState 推导 | 定时未执行任务→"未开始"（机器人侧无独立状态） | UNVERIFIED |
| sub_task_count | MissionPointNum | 直取 | UNVERIFIED |
| sub_tasks[].sub_task_id | 点位 ID (UUID) | MissionPointList 为**点位名列表**（如 "Point01,..."）→ 经 111006 PointList（ID↔Name）关联；查询不到置空 + WARN | UNVERIFIED |
| sub_tasks[].sub_task_name | 点位名 | 直取 | UNVERIFIED |
| sub_tasks[].target_x/y/theta | 111006 PointList.LocationX/Y/AngleYaw | 点位表关联；轮式坐标制待确认（澄清 B1） | UNVERIFIED |
| sub_tasks[].order | MissionPointList 序号 | 列表顺序即 order | UNVERIFIED |
| sub_tasks[].tps / estimated_duration | —— 无源 | 置空（253010 MissionETR 仅执行期可推） | UNVERIFIED |

## 3. 敏感字段过滤（强制）

111002 回复的 `Data.Network.*`（MQSerAddr/Port/User/Pwd、CamAddr/CamPwd、WiFi/Eth 凭据）**一律不透传**到平台侧 attributes；仅用于插件内部（引导核验时输出脱敏摘要：地址/端口可见，账号密码打码）。

## 4. 待转正清单

- [ ] 111002 真实报文（含 Basic/Network 实值）；DevType 实机值；
- [ ] 111006 点位表 ↔ MissionPointList 点位名关联样例；
- [ ] 371019 真实回复（MissionType 多类型样例）；
- [ ] 我方平台 robot_type/task_type 枚举确认。
