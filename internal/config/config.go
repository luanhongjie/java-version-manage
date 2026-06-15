package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"java-version-manage/internal/log"
)

// Config 管理 jvm 工具的配置文件
type Config struct {
	Current   string   `json:"current"`   // 当前使用的版本号
	Default   string   `json:"default"`   // 默认 JDK 版本号
	Installed []string `json:"installed"` // 已安装的版本列表
}

// JVMHome 返回 jvm 工具的根目录，默认在用户家目录下的 .jvm 文件夹
func JVMHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".jvm")
}

// ConfigPath 返回配置文件路径
func ConfigPath() string {
	return filepath.Join(JVMHome(), "config.json")
}

// Load 读取并解析配置文件
func Load() (*Config, error) {
	home := JVMHome()
	if _, err := os.Stat(home); os.IsNotExist(err) {
		// 首次使用，自动创建目录和空配置
		log.Debug("配置文件目录不存在，创建: %s", home)
		if err := os.MkdirAll(home, 0755); err != nil {
			return nil, err
		}
		cfg := &Config{Installed: []string{}}
		log.Debug("创建空配置文件")
		return cfg, cfg.Save()
	}

	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			log.Debug("配置文件不存在，创建新配置")
			cfg := &Config{Installed: []string{}}
			return cfg, cfg.Save()
		}
		log.Debug("读取配置文件失败: %v", err)
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Debug("解析配置文件失败: %v", err)
		return nil, err
	}
	log.Debug("配置已加载: current=%s, default=%s, 已安装 %d 个版本", cfg.Current, cfg.Default, len(cfg.Installed))
	return &cfg, nil
}

// Save 将配置写入文件
func (c *Config) Save() error {
	home := JVMHome()
	if _, err := os.Stat(home); os.IsNotExist(err) {
		if err := os.MkdirAll(home, 0755); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(ConfigPath(), data, 0644); err != nil {
		log.Debug("保存配置文件失败: %v", err)
		return err
	}
	log.Debug("配置已保存: current=%s, default=%s, 已安装 %d 个版本", c.Current, c.Default, len(c.Installed))
	return nil
}

// AddInstalled 将版本加入已安装列表（去重）
func (c *Config) AddInstalled(version string) {
	for _, v := range c.Installed {
		if v == version {
			return
		}
	}
	c.Installed = append(c.Installed, version)
}

// RemoveInstalled 从已安装列表中移除版本
func (c *Config) RemoveInstalled(version string) {
	for i, v := range c.Installed {
		if v == version {
			c.Installed = append(c.Installed[:i], c.Installed[i+1:]...)
			return
		}
	}
}
