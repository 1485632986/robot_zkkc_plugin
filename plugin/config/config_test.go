package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "nonexistent.env"), func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatalf("默认加载不应出错: %v", err)
	}
	if cfg.RobotBroker.Host != "192.168.3.237" {
		t.Errorf("RobotBroker.Host 默认值 = %q, 期望 192.168.3.237", cfg.RobotBroker.Host)
	}
	if cfg.RobotBroker.TCPPort != 1883 || cfg.RobotBroker.WSPort != 8083 || cfg.RobotBroker.TLSPort != 8883 {
		t.Errorf("Broker 端口默认值错误: %+v", cfg.RobotBroker)
	}
	if cfg.RobotBroker.TLSEnabled {
		t.Errorf("TLS 默认应为关闭")
	}
	if cfg.PlatformMQTT.ClientID != "zkx-adapter-01" {
		t.Errorf("PlatformMQTT.ClientID 默认值错误: %q", cfg.PlatformMQTT.ClientID)
	}
	if cfg.Media.UploadPath != "/csp/robot/image" {
		t.Errorf("Media.UploadPath 默认值错误: %q", cfg.Media.UploadPath)
	}
	if cfg.General.Timezone != "Asia/Shanghai" {
		t.Errorf("General.Timezone 默认值错误: %q", cfg.General.Timezone)
	}
	if cfg.General.KeepaliveSeconds != 60 || cfg.General.OnlineTimeoutSeconds != 90 || cfg.General.AggregateWindowSeconds != 5 {
		t.Errorf("General 时间类默认值错误: %+v", cfg.General)
	}
	if cfg.General.PCode != 0 {
		t.Errorf("General.PCode 默认值应为 0, got %d", cfg.General.PCode)
	}
	if got := cfg.MissingSecrets(); len(got) != 6 {
		t.Errorf("缺省状态下应缺 6 个凭据项, got %v", got)
	}
}

func TestEnvOverridesFileAndDefaults(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.env")
	content := "# 注释行\nROBOT_BROKER_HOST=file-host\nROBOT_BROKER_TCP_PORT=2883\n\nPLATFORM_MQTT_CLIENT_ID=\"file-client\"\n"
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"ROBOT_BROKER_HOST":  "env-host",
		"GENERAL_PCODE":      "3",
		"MEDIA_MINIO_BUCKET": "env-bucket",
	}
	lookup := func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}
	cfg, err := Load(file, lookup)
	if err != nil {
		t.Fatalf("Load 出错: %v", err)
	}
	// 环境变量优先于文件
	if cfg.RobotBroker.Host != "env-host" {
		t.Errorf("Host = %q, 期望 env-host", cfg.RobotBroker.Host)
	}
	// 环境变量未提供时用文件值
	if cfg.RobotBroker.TCPPort != 2883 {
		t.Errorf("TCPPort = %d, 期望文件值 2883", cfg.RobotBroker.TCPPort)
	}
	// 带引号的文件值应去引号
	if cfg.PlatformMQTT.ClientID != "file-client" {
		t.Errorf("ClientID = %q, 期望 file-client", cfg.PlatformMQTT.ClientID)
	}
	// 仅环境变量
	if cfg.General.PCode != 3 {
		t.Errorf("PCode = %d, 期望 3", cfg.General.PCode)
	}
	if cfg.Media.MinIOBucket != "env-bucket" {
		t.Errorf("MinIOBucket = %q, 期望 env-bucket", cfg.Media.MinIOBucket)
	}
}

func TestParseEnvFileInvalidLine(t *testing.T) {
	file := filepath.Join(t.TempDir(), "bad.env")
	if err := os.WriteFile(file, []byte("GOOD=1\nNO_EQUALS_HERE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := ParseEnvFile(file)
	if err == nil || !strings.Contains(err.Error(), "第 2 行") {
		t.Fatalf("应报第 2 行格式错误, got %v", err)
	}
}

func TestLoadIntParseError(t *testing.T) {
	lookup := func(k string) (string, bool) {
		if k == "ROBOT_BROKER_TCP_PORT" {
			return "abc", true
		}
		return "", false
	}
	_, err := Load(filepath.Join(t.TempDir(), "x.env"), lookup)
	if err == nil || !strings.Contains(err.Error(), "ROBOT_BROKER_TCP_PORT") {
		t.Fatalf("应报 ROBOT_BROKER_TCP_PORT 非整数错误, got %v", err)
	}
}

func TestLoadBoolParseError(t *testing.T) {
	lookup := func(k string) (string, bool) {
		if k == "MEDIA_MINIO_USE_SSL" {
			return "yes", true
		}
		return "", false
	}
	_, err := Load(filepath.Join(t.TempDir(), "x.env"), lookup)
	if err == nil || !strings.Contains(err.Error(), "MEDIA_MINIO_USE_SSL") {
		t.Fatalf("应报 MEDIA_MINIO_USE_SSL 非布尔错误, got %v", err)
	}
}

func TestLookupEmptyStringFallsBackToFile(t *testing.T) {
	// 环境变量存在但为空白：应回退到文件值而非视为覆盖
	file := filepath.Join(t.TempDir(), "e.env")
	if err := os.WriteFile(file, []byte("PLATFORM_MQTT_HOST=file-mqtt\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(file, func(k string) (string, bool) { return "   ", true })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PlatformMQTT.Host != "file-mqtt" {
		t.Errorf("空白环境变量应回退文件值, got %q", cfg.PlatformMQTT.Host)
	}
}
