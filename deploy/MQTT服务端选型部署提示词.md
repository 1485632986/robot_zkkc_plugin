# 提示词：MQTT 服务端选型与部署（Go 平台 + 内网服务器）

> 使用说明：整段复制给 AI 助手（或作为开发工单）。占位符 `<...>` 由你填写；**不要把真实密码写进本提示词或交付物**。

---

【角色】你是一名资深物联网平台架构师 + 运维工程师，熟悉 MQTT broker 运维与 Go 后端开发。

【背景】我方巡检平台基于 Go 开发协议适配插件，对接中科开创轮式巡检机器人《机器人通用协议（轮式）V5.3》。架构分工：
- 我方：自建 MQTT broker（内网服务器），指定 productId 与 deviceNum 命名规则；
- 机器人厂商：通过协议 111001（配置通用属性）修改机器人 Network.MQSerAddr/Port/User/Pwd 与 ImgUploadUrl，把机器人 MQTT 客户端指向我方 broker；
- 机器人是 MQTT **客户端**，主动外连我方 broker；我方 Go 插件作为另一个客户端挂到同一 broker：订阅 `/{productId}/{deviceNum}/property|event|function|config|map/post` 采集数据，发布对应 `get` 主题下发指令。
- 协议主题（七类，/get 平台下发、/post 设备上送）：property（实时状态 121001/121002）、event（告警+通知）、function（任务/命令）、ntp（时钟 111005）、upgrade（OTA）、config（111001/111002/111003/111004）、map（111006/111007）。

【部署目标】
- 服务器：内网 Linux 服务器 192.168.3.237（SSH 端口 22，root 登录；登录凭据我方线下保管，**任何交付物不得包含真实密码**）；
- 部署形态优先 Docker/docker-compose（若服务器未装 Docker，先给出安装方案或改用二进制+systemd 方案）；
- 监听：1883（TCP，机器人与插件用）+ 8083（WebSocket，调试用 MQTTX）+ 预留 8883（TLS，二期启用）；1883/8083 仅限内网网段访问。

【前置澄清（请你在方案开头列出）】
1. productId：由我方按设备类型分配（对应协议"productId 根据设备类型不同，平台指定"），本阶段先定一个测试值（如 `100`），请给出命名管理建议；
2. deviceNum：**必须与机器人出厂 DevID/序列号一致**（如 csp_robot_xxx_2411290144），需向厂商索取测试机实际值，不能自定义——请在方案中标注为"向厂商索取项"；
3. 192.168.3.237 为内网地址：请输出"机器人所在网段 → 192.168.3.237:1883 网络可达性核查清单"（路由/防火墙/跨网段互通），作为交给厂商网络侧的前置项。

【任务】
1. **选型**：在以下开源 MQTT broker 中给出推荐并说明理由（结合 Go 生态 paho.mqtt.golang / eclipse paho.golang 兼容性、每设备独立账号、按 topic 前缀 ACL、TLS、WebSocket、Dashboard、内存占用、Docker 支持）：EMQX 5.x、mochi-mqtt（纯 Go 可内嵌进插件进程）、Mosquitto、NanoMQ、RabbitMQ+MQTT 插件。给出"生产推荐"与"POC 快速方案"两个结论（例如：POC 用 mochi-mqtt 内嵌 or EMQX 单容器；生产用 EMQX），不许只给一个名字。
2. **部署交付物**：
   - docker-compose.yml（或 systemd 单元），含数据卷、日志卷、重启策略、资源限制；
   - broker 核心配置：禁匿名（allow_anonymous=false）、监听配置、会话与消息参数（与 60s 心跳匹配的 keepalive 策略）、QoS 支持、日志等级与留存；
   - 认证与 ACL 方案：为机器人创建独立账号（示例：robot_dev01），ACL 限定该账号仅能访问 `/{productId}/{deviceNum}/#`；为 Go 插件创建插件账号，可订阅全部 post、发布全部 get；附 ACL 文件/规则全文；
   - 防火墙与安全基线：端口放行清单、禁 root 直连 broker 管理面、TLS 8883 的自签证书生成步骤（二期）；
   - MQTTX/命令行验证脚本：连接、订阅 `#`、发布一条测试 `function/get`（用假 CmdID 即可，说明真实指令下发属后续阶段）；
   - Go 侧最小示例：paho.mqtt.golang 连接（CleanSession=false、QoS1、遗嘱预置示例）订阅 `#` 并打印报文的 main.go；
3. **验收标准**（写成 checklist）：匿名连接被拒；robot 账号只能收发自己前缀；插件账号全量读写；WebSocket 调试可连；服务重启后会话恢复（持久会话）验证步骤。
4. **厂商交接单**：输出一份《111001 配置变更需求单》模板，供厂商把机器人配置改为：MQSerAddr=192.168.3.237、MQSerPort=1883、MQSerUser/MQSerPwd=<机器人账号>、ImgUploadUrl=http://192.168.3.237:<插件HTTP端口>/csp/robot/image；并注明改完需 111002 读回核验。
5. **风险与回退**：机器人改配置连接我方 broker 后，厂商平台侧该机会显示离线——列出测试窗口协调项与回退步骤（改回原 MQSerAddr）。

【输出格式】
按"①选型结论 ②部署步骤（含命令，可复制执行）③配置文件全文 ④ACL 全文 ⑤验证脚本 ⑥Go 示例 ⑦验收 checklist ⑧厂商交接单模板 ⑨风险与回退"九节输出。所有命令标注在 192.168.3.237 上执行；涉及密码一律用 `<占位符>`。

【安全红线】
- 交付物中禁止出现真实密码/密钥；凭据通过环境变量或部署时输入；
- 不要在公网暴露 1883/8083；Dashboard/API 端口仅限内网管理网段。

---

## 附：给厂商的配套索取项（随交接单一并发送）
1. 测试机器人的实际 DevID/deviceNum 清单（deviceNum 必须与出厂一致）；
2. 111001 下发通道（REST type=0 账号或现场工具）与书面许可；
3. 改配置后机器人重连行为说明（是否需 361006/重启生效）；
4. 机器人侧 keepalive/QoS 建议值（用于 broker 会话参数调优）。
