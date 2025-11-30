package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// MCPConfig 表示MCP配置文件结构
type MCPConfig struct {
	// Servers 服务器列表
	Servers map[string]MCPServerConfig `json:"servers"`

	// MCPServers 兼容旧版本的服务器列表字段
	MCPServers map[string]MCPServerConfig `json:"mcpServers"`

	// Inputs 输入配置
	Inputs []interface{} `json:"inputs"`
}

// MCPServerConfig 表示MCP服务器配置
type MCPServerConfig struct {
	// URL 服务器URL（HTTP类型）
	URL string `json:"url"`

	// Type 服务器类型（http或stdio）
	Type string `json:"type"`

	// Command 命令（stdio类型）
	Command string `json:"command"`

	// Args 命令参数（stdio类型）
	Args []string `json:"args"`

	// Env 环境变量（stdio类型）
	Env map[string]string `json:"env"`

	// Headers 自定义HTTP头（HTTP类型）
	Headers map[string]string `json:"headers"`
}

// LoadMCPConfig 加载MCP配置文件
func LoadMCPConfig(configPath string) (*MCPConfig, error) {
	var fileContent []byte
	var err error

	// 如果提供了配置文件路径，直接使用该路径
	if configPath != "" {
		// 检查配置文件是否存在
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			return nil, fmt.Errorf("配置文件不存在: %s", configPath)
		}
		// 读取配置文件内容
		fileContent, err = os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("读取配置文件失败: %v", err)
		}
	} else {
		// 否则，尝试在默认位置查找配置文件
		defaultPaths := []string{"./mcp.json", "$HOME/.mcp/mcp.json", "/etc/mcp/mcp.json"}
		found := false

		for _, path := range defaultPaths {
			// 替换环境变量
			resolvedPath := os.ExpandEnv(path)
			// 检查配置文件是否存在
			if _, err := os.Stat(resolvedPath); err == nil {
				// 读取配置文件内容
				fileContent, err = os.ReadFile(resolvedPath)
				if err != nil {
					continue
				}
				found = true
				break
			}
		}

		if !found {
			return nil, fmt.Errorf("未找到配置文件，请通过--config参数指定配置文件路径")
		}
	}

	// 解析配置文件
	var config MCPConfig
	if err := json.Unmarshal(fileContent, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 如果servers字段为空但mcpservers字段不为空，使用mcpservers字段
	if len(config.Servers) == 0 && len(config.MCPServers) > 0 {
		config.Servers = config.MCPServers
	}

	// 处理环境变量替换
	processServerConfig(&config)

	return &config, nil
}

// processServerConfig 处理服务器配置中的环境变量替换
func processServerConfig(config *MCPConfig) {
	for serverName, serverConfig := range config.Servers {
		// 替换URL中的环境变量
		serverConfig.URL = replaceEnvVars(serverConfig.URL, serverConfig.Env)

		// 替换命令中的环境变量
		serverConfig.Command = replaceEnvVars(serverConfig.Command, serverConfig.Env)

		// 替换参数中的环境变量
		for i, arg := range serverConfig.Args {
			serverConfig.Args[i] = replaceEnvVars(arg, serverConfig.Env)
		}

		// 替换HTTP头中的环境变量
		if serverConfig.Headers != nil {
			for key, value := range serverConfig.Headers {
				serverConfig.Headers[key] = replaceEnvVars(value, serverConfig.Env)
			}
		}

		// 将修改后的配置放回map中
		config.Servers[serverName] = serverConfig
	}
}

// replaceEnvVars 替换字符串中的环境变量，格式为$VAR_NAME
// 优先级：系统环境变量 > 配置文件env字段 > 原始格式
func replaceEnvVars(s string, envMap map[string]string) string {
	return os.Expand(s, func(envVar string) string {
		// 1. 首先检查系统环境变量
		value := os.Getenv(envVar)
		if value != "" {
			return value
		}

		// 2. 如果系统环境变量不存在，检查配置文件中的env字段
		if envMap != nil {
			if configValue, exists := envMap[envVar]; exists && configValue != "" {
				return configValue
			}
		}

		// 3. 如果两者都不存在，保留原始格式
		return "$" + envVar
	})
}

// getDefaultConfigPath 获取默认配置文件路径
func getDefaultConfigPath() string {
	// 检查当前目录
	if _, err := os.Stat("./mcp.json"); err == nil {
		return "./mcp.json"
	}

	// 检查用户主目录
	homeDir, err := os.UserHomeDir()
	if err == nil {
		configPath := filepath.Join(homeDir, ".mcp", "mcp.json")
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}
	}

	// 检查系统配置目录
	configPath := "/etc/mcp/mcp.json"
	if _, err := os.Stat(configPath); err == nil {
		return configPath
	}

	// 默认返回当前目录下的mcp.json
	return "./mcp.json"
}
