package config

import (
	"os"
	"strconv"
)

// Config 对应 Java 的 com.xsq.Config（读系统属性），Go 里用环境变量 + 默认值。
type Config struct {
	DataDir      string // 数据目录（workparam.json / accounts.json / 日志）
	LogKeepDays  int    // 日志保留天数
	LogKeepCount int    // 日志保留条数
	HTTPPort     int    // HTTP 直接监听端口（默认 8083；gateway 已移除）
}

func Load() *Config {
	return &Config{
		DataDir:      getEnv("APP_DATA_DIR", "./data"),
		LogKeepDays:  getEnvInt("APP_LOG_KEEP_DAYS", 30),
		LogKeepCount: getEnvInt("APP_LOG_KEEP_COUNT", 100),
		HTTPPort:     getEnvInt("APP_HTTP_PORT", 8083),
	}
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getEnvInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
