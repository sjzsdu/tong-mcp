package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestLoadMCPConfig 测试加载MCP配置文件
func TestLoadMCPConfig(t *testing.T) {
	// 测试加载有效的配置文件
	config, err := LoadMCPConfig("../../testdata/mcp.json")
	assert.NoError(t, err)
	assert.NotNil(t, config)
	assert.Len(t, config.Servers, 3)

	// 测试github服务
	githubServer, exists := config.Servers["github"]
	assert.True(t, exists)
	assert.Equal(t, "https://api.githubcopilot.com/mcp/", githubServer.URL)
	assert.Equal(t, "http", githubServer.Type)

	// 测试playwright服务
	playwrightServer, exists := config.Servers["playwright"]
	assert.True(t, exists)
	assert.Equal(t, "npx", playwrightServer.Command)
	assert.Equal(t, []string{"@playwright/mcp@latest"}, playwrightServer.Args)
	assert.Equal(t, "stdio", playwrightServer.Type)

	// 测试Figma服务
	figmaServer, exists := config.Servers["Figma"]
	assert.True(t, exists)
	assert.Equal(t, "https://mcp.figma.com/mcp", figmaServer.URL)
	assert.Equal(t, "http", figmaServer.Type)
}

// TestLoadMCPConfig_FileNotFound 测试加载不存在的配置文件
func TestLoadMCPConfig_FileNotFound(t *testing.T) {
	// 测试加载不存在的配置文件
	_, err := LoadMCPConfig("../../testdata/not_exist.json")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "配置文件不存在")
}
