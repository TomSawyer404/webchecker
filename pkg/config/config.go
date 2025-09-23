package config

import (
	"os"
	"time"

	"github.com/BurntSushi/toml"
)

// Config 存储应用程序的所有配置
type Config struct {
	Timeout         int               `toml:"timeout"`
	Concurrency     int               `toml:"concurrency"`
	UserAgent       string            `toml:"user_agent"`
	Cookies         string            `toml:"cookies"`
	Headers         map[string]string `toml:"headers"`
	FollowRedirects bool              `toml:"follow_redirects"` // 新增：是否跟随重定向
}

// Load 从指定路径加载TOML配置文件
func Load(path string) (Config, error) {
	// 默认配置
	defaultConfig := Config{
		Timeout:     10,
		Concurrency: 50,
		UserAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		Cookies:     "",
		Headers: map[string]string{
			"Accept":          "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
			"Accept-Language": "en-US,en;q=0.5",
		},
	}

	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return defaultConfig, nil
	}

	// 读取并解析配置文件
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return defaultConfig, err
	}

	// 合并配置 - 使用默认值填充未设置的字段
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultConfig.Timeout
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = defaultConfig.Concurrency
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = defaultConfig.UserAgent
	}
	if cfg.Headers == nil {
		cfg.Headers = defaultConfig.Headers
	}

	return cfg, nil
}

// GetTimeout 将超时转换为time.Duration类型
func (c *Config) GetTimeout() time.Duration {
	return time.Duration(c.Timeout) * time.Second
}
