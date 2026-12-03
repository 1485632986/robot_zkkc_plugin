// Package config 提供插件配置加载：.env 文件 + 环境变量覆盖（环境变量优先级更高）。
//
// 红线（agent.md §4）：任何真实凭据不入库——本包不携带任何默认密码，
// MinIO/账号类键值缺失时不编造默认值，由调用方决定是否视为致命错误。
package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// RobotBroker 我方自建的机器人侧 Broker（机器人作为客户端外连至此）。
type RobotBroker struct {
	Host       string
	TCPPort    int
	WSPort     int
	TLSPort    int
	TLSEnabled bool
	Username   string
	Password   string
}

// PlatformMQTT 我方巡检平台侧 MQTT 接入参数（插件以"设备"身份连接）。
type PlatformMQTT struct {
	Host     string
	Port     int
	ClientID string
	Username string
	Password string
}

// Media HTTP 文件接收端与 MinIO 对象存储参数。
type Media struct {
	ListenAddr     string
	UploadPath     string
	MinIOEndpoint  string
	MinIOBucket    string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOUseSSL    bool
}

// General 通用运行参数（时区、心跳、在线判定、聚合窗口、平台代号）。
type General struct {
	Timezone               string
	KeepaliveSeconds       int
	OnlineTimeoutSeconds   int
	AggregateWindowSeconds int
	PCode                  int
}

// Config 聚合全部配置段。
type Config struct {
	RobotBroker  RobotBroker
	PlatformMQTT PlatformMQTT
	Media        Media
	General      General
}

// Load 依次读取 envFile（不存在则跳过）与环境变量，环境变量优先。
// lookup 允许测试注入；生产调用方传 os.LookupEnv。
func Load(envFile string, lookup func(string) (string, bool)) (*Config, error) {
	fileVars, err := ParseEnvFile(envFile)
	if err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	get := func(key string) (string, bool) {
		if v, ok := lookup(key); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v), true
		}
		if v, ok := fileVars[key]; ok {
			return v, true
		}
		return "", false
	}
	getInt := func(key string, def int) (int, error) {
		v, ok := get(key)
		if !ok {
			return def, nil
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("配置项 %s=%q 不是合法整数: %w", key, v, err)
		}
		return n, nil
	}
	getBool := func(key string, def bool) (bool, error) {
		v, ok := get(key)
		if !ok {
			return def, nil
		}
		b, err := strconv.ParseBool(v)
		if err != nil {
			return false, fmt.Errorf("配置项 %s=%q 不是合法布尔值: %w", key, v, err)
		}
		return b, nil
	}
	getStr := func(key, def string) string {
		if v, ok := get(key); ok {
			return v
		}
		return def
	}

	cfg := &Config{}
	var err2 error

	cfg.RobotBroker.Host = getStr("ROBOT_BROKER_HOST", "192.168.3.237")
	if cfg.RobotBroker.TCPPort, err2 = getInt("ROBOT_BROKER_TCP_PORT", 1883); err2 != nil {
		return nil, err2
	}
	if cfg.RobotBroker.WSPort, err2 = getInt("ROBOT_BROKER_WS_PORT", 8083); err2 != nil {
		return nil, err2
	}
	if cfg.RobotBroker.TLSPort, err2 = getInt("ROBOT_BROKER_TLS_PORT", 8883); err2 != nil {
		return nil, err2
	}
	if cfg.RobotBroker.TLSEnabled, err2 = getBool("ROBOT_BROKER_TLS_ENABLED", false); err2 != nil {
		return nil, err2
	}
	cfg.RobotBroker.Username = getStr("ROBOT_BROKER_USERNAME", "")
	cfg.RobotBroker.Password = getStr("ROBOT_BROKER_PASSWORD", "")

	cfg.PlatformMQTT.Host = getStr("PLATFORM_MQTT_HOST", "127.0.0.1")
	if cfg.PlatformMQTT.Port, err2 = getInt("PLATFORM_MQTT_PORT", 1883); err2 != nil {
		return nil, err2
	}
	cfg.PlatformMQTT.ClientID = getStr("PLATFORM_MQTT_CLIENT_ID", "zkx-adapter-01")
	cfg.PlatformMQTT.Username = getStr("PLATFORM_MQTT_USERNAME", "")
	cfg.PlatformMQTT.Password = getStr("PLATFORM_MQTT_PASSWORD", "")

	cfg.Media.ListenAddr = getStr("MEDIA_LISTEN_ADDR", ":18080")
	cfg.Media.UploadPath = getStr("MEDIA_UPLOAD_PATH", "/csp/robot/image")
	cfg.Media.MinIOEndpoint = getStr("MEDIA_MINIO_ENDPOINT", "127.0.0.1:9000")
	cfg.Media.MinIOBucket = getStr("MEDIA_MINIO_BUCKET", "robot-media")
	cfg.Media.MinIOAccessKey = getStr("MEDIA_MINIO_ACCESS_KEY", "")
	cfg.Media.MinIOSecretKey = getStr("MEDIA_MINIO_SECRET_KEY", "")
	if cfg.Media.MinIOUseSSL, err2 = getBool("MEDIA_MINIO_USE_SSL", false); err2 != nil {
		return nil, err2
	}

	cfg.General.Timezone = getStr("GENERAL_TIMEZONE", "Asia/Shanghai")
	if cfg.General.KeepaliveSeconds, err2 = getInt("GENERAL_KEEPALIVE_SECONDS", 60); err2 != nil {
		return nil, err2
	}
	if cfg.General.OnlineTimeoutSeconds, err2 = getInt("GENERAL_ONLINE_TIMEOUT_SECONDS", 90); err2 != nil {
		return nil, err2
	}
	if cfg.General.AggregateWindowSeconds, err2 = getInt("GENERAL_AGGREGATE_WINDOW_SECONDS", 5); err2 != nil {
		return nil, err2
	}
	if cfg.General.PCode, err2 = getInt("GENERAL_PCODE", 0); err2 != nil {
		return nil, err2
	}
	return cfg, nil
}

// MissingSecrets 返回仍为空的凭据类配置项清单（供启动自检提示，非致命）。
func (c *Config) MissingSecrets() []string {
	var missing []string
	if c.RobotBroker.Username == "" {
		missing = append(missing, "ROBOT_BROKER_USERNAME")
	}
	if c.RobotBroker.Password == "" {
		missing = append(missing, "ROBOT_BROKER_PASSWORD")
	}
	if c.PlatformMQTT.Username == "" {
		missing = append(missing, "PLATFORM_MQTT_USERNAME")
	}
	if c.PlatformMQTT.Password == "" {
		missing = append(missing, "PLATFORM_MQTT_PASSWORD")
	}
	if c.Media.MinIOAccessKey == "" {
		missing = append(missing, "MEDIA_MINIO_ACCESS_KEY")
	}
	if c.Media.MinIOSecretKey == "" {
		missing = append(missing, "MEDIA_MINIO_SECRET_KEY")
	}
	return missing
}

// ParseEnvFile 解析 KEY=VALUE 格式的 .env 文件：跳过空行与 # 注释行，
// 支持可选的成对双引号；遇到无 "=" 的非空行返回错误。
// 文件不存在时返回空 map 与 nil 错误（.env 为可选配置）。
func ParseEnvFile(path string) (map[string]string, error) {
	vars := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return vars, nil
		}
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.Index(line, "=")
		if eq <= 0 {
			return nil, fmt.Errorf("第 %d 行格式非法（缺少 KEY=）: %q", lineNo, line)
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if len(val) >= 2 && strings.HasPrefix(val, `"`) && strings.HasSuffix(val, `"`) {
			val = val[1 : len(val)-1]
		}
		vars[key] = val
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return vars, nil
}
