package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Server 表示一个VPN服务器配置
type Server struct {
	Name         string `json:"name"`
	Address      string `json:"address"`
	Type         string `json:"type"` // l2tp, openvpn, wireguard
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"`
	SharedSecret string `json:"shared_secret,omitempty"`
}

// Config 表示整个配置文件结构
type Config struct {
	DefaultServer string   `json:"default_server"`
	Servers       []Server `json:"servers"`
}

// LoadConfig 从指定路径加载配置文件
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("配置文件不存在: %s (使用 'company-vpn init' 创建)", path)
		}
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &cfg, nil
}

// SaveConfig 将配置保存到指定路径
func (c *Config) SaveConfig(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

// GetServer 根据名称获取服务器配置
func (c *Config) GetServer(name string) *Server {
	for _, server := range c.Servers {
		if server.Name == name {
			return &server
		}
	}
	return nil
}

// RemoveServer 删除指定名称的服务器
func (c *Config) RemoveServer(name string) error {
	for i, server := range c.Servers {
		if server.Name == name {
			c.Servers = append(c.Servers[:i], c.Servers[i+1:]...)
			if c.DefaultServer == name {
				c.DefaultServer = ""
			}
			return nil
		}
	}
	return fmt.Errorf("服务器不存在: %s", name)
}
