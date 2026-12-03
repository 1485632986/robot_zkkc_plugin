// Command adapter 是中科开创轮式巡检机器人 → 我方巡检平台协议适配插件的入口。
//
// M0 阶段仅完成配置加载与启动自检；MQTT 双端桥接（M1）、上行映射与 HTTP 媒体面（M2）、
// 下行控制与任务管理（M3）按 ROADMAP.md 里程碑逐步接入。
package main

import (
	"fmt"
	"os"

	"github.com/1485632986/robot_zkkc_plugin/plugin/config"
)

const version = "0.1.0-m0"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "adapter 启动失败:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(".env", os.LookupEnv)
	if err != nil {
		return err
	}

	fmt.Printf("adapter %s 启动自检通过\n", version)
	fmt.Printf("  机器人侧 broker : %s (TCP %d / WS %d / TLS %d enabled=%v)\n",
		cfg.RobotBroker.Host, cfg.RobotBroker.TCPPort, cfg.RobotBroker.WSPort, cfg.RobotBroker.TLSPort, cfg.RobotBroker.TLSEnabled)
	fmt.Printf("  平台侧 broker   : %s:%d clientID=%s\n",
		cfg.PlatformMQTT.Host, cfg.PlatformMQTT.Port, cfg.PlatformMQTT.ClientID)
	fmt.Printf("  HTTP 文件接收   : %s%s (MinIO %s bucket=%s)\n",
		cfg.Media.ListenAddr, cfg.Media.UploadPath, cfg.Media.MinIOEndpoint, cfg.Media.MinIOBucket)
	fmt.Printf("  通用参数        : 时区=%s keepalive=%ds 在线超时=%ds 聚合窗口=%ds PCode=%d\n",
		cfg.General.Timezone, cfg.General.KeepaliveSeconds, cfg.General.OnlineTimeoutSeconds, cfg.General.AggregateWindowSeconds, cfg.General.PCode)

	if missing := cfg.MissingSecrets(); len(missing) > 0 {
		fmt.Printf("  [提示] 以下凭据尚未提供（M0 允许为空，M1 联调前必须经 .env 注入）: %v\n", missing)
	}
	return nil
}
