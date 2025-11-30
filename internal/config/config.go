package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config 表示配置结构
type Config struct {
	// Client 客户端配置
	Client ClientConfig `mapstructure:"client"`

	// Server 服务器配置
	Server ServerConfig `mapstructure:"server"`

	// Plugins 插件配置
	Plugins PluginsConfig `mapstructure:"plugins"`
}

// ClientConfig 表示客户端配置
type ClientConfig struct {
	// DefaultProtocol 默认协议
	DefaultProtocol string `mapstructure:"default_protocol"`

	// Timeout 超时时间（秒）
	Timeout int `mapstructure:"timeout"`
}

// ServerConfig 表示服务器配置
type ServerConfig struct {
	// DefaultAddr 默认监听地址
	DefaultAddr string `mapstructure:"default_addr"`

	// DefaultProtocol 默认协议
	DefaultProtocol string `mapstructure:"default_protocol"`

	// ToolCapabilities 是否支持工具调用
	ToolCapabilities bool `mapstructure:"tool_capabilities"`
}

// PluginsConfig 表示插件配置
type PluginsConfig struct {
	// PluginDir 插件目录
	PluginDir string `mapstructure:"plugin_dir"`

	// EnabledPlugins 启用的插件列表
	EnabledPlugins []string `mapstructure:"enabled_plugins"`
}

// GlobalConfig 表示全局配置实例
var GlobalConfig *Config

// LoadConfig 加载配置
func LoadConfig(configPath string) (*Config, error) {
	// 创建Viper实例
	v := viper.New()

	// 设置默认配置
	setDefaultConfig(v)

	// 如果提供了配置文件路径，则使用该路径
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// 否则，在默认位置查找配置文件
		v.SetConfigName("mcp")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("$HOME/.mcp")
		v.AddConfigPath("/etc/mcp")
	}

	// 读取环境变量
	v.AutomaticEnv()
	v.SetEnvPrefix("MCP")

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		// 如果配置文件不存在，使用默认配置
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("读取配置文件失败: %v", err)
		}
		fmt.Println("未找到配置文件，使用默认配置")
	}

	// 解析配置
	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置失败: %v", err)
	}

	// 设置全局配置
	GlobalConfig = &config

	return &config, nil
}

// setDefaultConfig 设置默认配置
func setDefaultConfig(v *viper.Viper) {
	// 客户端默认配置
	v.SetDefault("client.default_protocol", "http")
	v.SetDefault("client.timeout", 30)

	// 服务器默认配置
	v.SetDefault("server.default_addr", "localhost:8080")
	v.SetDefault("server.default_protocol", "http")
	v.SetDefault("server.tool_capabilities", true)

	// 插件默认配置
	v.SetDefault("plugins.plugin_dir", "./plugins")
	v.SetDefault("plugins.enabled_plugins", []string{})
}

// SaveConfig 保存配置
func SaveConfig(config *Config, configPath string) error {
	// 创建Viper实例
	v := viper.New()

	// 设置配置
	v.Set("client", config.Client)
	v.Set("server", config.Server)
	v.Set("plugins", config.Plugins)

	// 如果提供了配置文件路径，则使用该路径
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// 否则，使用默认路径
		v.SetConfigName("mcp")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("$HOME/.mcp")
		v.AddConfigPath("/etc/mcp")

		// 获取配置文件路径
		configPath := v.ConfigFileUsed()
		if configPath == "" {
			// 如果配置文件不存在，使用当前目录
			configPath = "./mcp.yaml"
		}
		v.SetConfigFile(configPath)
	}

	// 确保配置文件所在目录存在
	configFile := v.ConfigFileUsed()
	if configFile != "" {
		configDir := filepath.Dir(configFile)
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return fmt.Errorf("创建配置目录失败: %v", err)
		}
	}

	// 写入配置文件
	if err := v.WriteConfig(); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}
