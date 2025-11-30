package client

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/sjzsdu/tong-mcp/internal/config"
)

// ToolInfo 表示工具信息
type ToolInfo struct {
	Name        string
	Description string
	Parameters  []ParameterInfo
}

// ParameterInfo 表示参数信息
type ParameterInfo struct {
	Name        string
	Type        string
	Description string
	Required    bool
}

// ListTools 列出服务提供的所有工具
// 注意：此函数仅用于直接调用，不处理配置文件中的环境变量和自定义头
// 配置文件中的环境变量和自定义头由cli层处理
func ListTools(ctx context.Context, serviceURL string) ([]ToolInfo, error) {
	// 添加超时上下文，避免死锁
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// 创建MCP客户端
	var mcpClient *client.Client
	var err error

	// 根据URL协议类型选择客户端类型
	if strings.HasPrefix(serviceURL, "http://") || strings.HasPrefix(serviceURL, "https://") {
		// HTTP客户端
		mcpClient, err = client.NewStreamableHttpClient(serviceURL)
	} else if strings.HasPrefix(serviceURL, "stdio://") {
		// stdio客户端
		// 解析stdio URL格式: stdio://command/arg1/arg2
		parts := strings.Split(serviceURL, "//")
		if len(parts) < 2 {
			return nil, fmt.Errorf("stdio URL格式错误: %s", serviceURL)
		}
		cmdParts := strings.Split(parts[1], "/")
		if len(cmdParts) < 1 {
			return nil, fmt.Errorf("stdio URL格式错误: %s", serviceURL)
		}
		command := cmdParts[0]
		args := cmdParts[1:]
		mcpClient, err = client.NewStdioMCPClient(command, nil, args...)
	} else {
		// 不支持的协议
		return nil, fmt.Errorf("不支持的协议: %s", serviceURL)
	}

	if err != nil {
		return nil, fmt.Errorf("创建客户端失败: %v", err)
	}

	// 初始化客户端
	_, err = mcpClient.Initialize(ctx, mcp.InitializeRequest{
		Params: mcp.InitializeParams{
			Capabilities: mcp.ClientCapabilities{},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("初始化客户端失败: %v", err)
	}

	// 列出工具
	listResult, err := mcpClient.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, fmt.Errorf("获取工具列表失败: %v", err)
	}

	// 转换为我们的ToolInfo结构
	var tools []ToolInfo
	for _, tool := range listResult.Tools {
		// 简化实现，只返回工具基本信息，不包含参数细节
		tools = append(tools, ToolInfo{
			Name:        tool.Name,
			Description: tool.Description,
			Parameters:  []ParameterInfo{},
		})
	}

	return tools, nil
}

// ListToolsWithConfig 列出服务提供的所有工具，支持配置文件中的环境变量和自定义头
func ListToolsWithConfig(ctx context.Context, serverConfig config.MCPServerConfig) ([]ToolInfo, error) {
	// 添加超时上下文，避免死锁
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// 创建MCP客户端
	var mcpClient *client.Client
	var err error

	// 推断服务类型
	// 如果配置中包含Command和Args字段，那么它应该是stdio类型
	// 如果配置中包含URL字段，那么它应该是http类型
	serverType := serverConfig.Type
	if serverType == "" {
		if serverConfig.Command != "" || len(serverConfig.Args) > 0 {
			serverType = "stdio"
		} else if serverConfig.URL != "" {
			serverType = "http"
		}
	}

	// 根据服务类型选择客户端类型
	if serverType == "http" {
		// HTTP客户端
		// 准备客户端选项
		var options []transport.StreamableHTTPCOption

		// 添加自定义HTTP头
		if len(serverConfig.Headers) > 0 {
			headers := make(map[string]string)
			// 添加配置文件中的自定义头
			for key, value := range serverConfig.Headers {
				headers[key] = value
			}
			options = append(options, transport.WithHTTPHeaders(headers))
		}

		// 创建HTTP客户端
		mcpClient, err = client.NewStreamableHttpClient(serverConfig.URL, options...)
	} else if serverType == "stdio" {
		// stdio客户端
		mcpClient, err = client.NewStdioMCPClient(serverConfig.Command, nil, serverConfig.Args...)
	} else {
		// 不支持的协议
		return nil, fmt.Errorf("不支持的服务类型: %s", serverType)
	}

	if err != nil {
		return nil, fmt.Errorf("创建客户端失败: %v", err)
	}

	// 初始化客户端
	_, err = mcpClient.Initialize(ctx, mcp.InitializeRequest{
		Params: mcp.InitializeParams{
			Capabilities: mcp.ClientCapabilities{},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("初始化客户端失败: %v", err)
	}

	// 列出工具
	listResult, err := mcpClient.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, fmt.Errorf("获取工具列表失败: %v", err)
	}

	// 转换为我们的ToolInfo结构
	var tools []ToolInfo
	for _, tool := range listResult.Tools {
		// 简化实现，只返回工具基本信息，不包含参数细节
		tools = append(tools, ToolInfo{
			Name:        tool.Name,
			Description: tool.Description,
			Parameters:  []ParameterInfo{},
		})
	}

	return tools, nil
}

// CallTool 调用指定工具
func CallTool(ctx context.Context, serviceURL, toolName string, params map[string]interface{}) (interface{}, error) {
	// 添加超时上下文，避免死锁
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// 创建MCP客户端
	var mcpClient *client.Client
	var err error

	// 根据URL协议类型选择客户端类型
	if strings.HasPrefix(serviceURL, "http://") || strings.HasPrefix(serviceURL, "https://") {
		// HTTP客户端
		mcpClient, err = client.NewStreamableHttpClient(serviceURL)
	} else if strings.HasPrefix(serviceURL, "stdio://") {
		// stdio客户端
		// 解析stdio URL格式: stdio://command/arg1/arg2
		parts := strings.Split(serviceURL, "//")
		if len(parts) < 2 {
			return nil, fmt.Errorf("stdio URL格式错误: %s", serviceURL)
		}
		cmdParts := strings.Split(parts[1], "/")
		if len(cmdParts) < 1 {
			return nil, fmt.Errorf("stdio URL格式错误: %s", serviceURL)
		}
		command := cmdParts[0]
		args := cmdParts[1:]
		mcpClient, err = client.NewStdioMCPClient(command, nil, args...)
	} else {
		// 不支持的协议
		return nil, fmt.Errorf("不支持的协议: %s", serviceURL)
	}

	if err != nil {
		return nil, fmt.Errorf("创建客户端失败: %v", err)
	}

	// 初始化客户端
	_, err = mcpClient.Initialize(ctx, mcp.InitializeRequest{
		Params: mcp.InitializeParams{
			Capabilities: mcp.ClientCapabilities{},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("初始化客户端失败: %v", err)
	}

	// 调用工具
	callResult, err := mcpClient.CallTool(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      toolName,
			Arguments: params,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("调用工具失败: %v", err)
	}

	return callResult.Result, nil
}

// CallToolWithConfig 调用指定工具，支持配置文件中的环境变量和自定义头
func CallToolWithConfig(ctx context.Context, serverConfig config.MCPServerConfig, toolName string, params map[string]interface{}) (interface{}, error) {
	// 添加超时上下文，避免死锁
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// 创建MCP客户端
	var mcpClient *client.Client
	var err error

	// 推断服务类型
	// 如果配置中包含Command和Args字段，那么它应该是stdio类型
	// 如果配置中包含URL字段，那么它应该是http类型
	serverType := serverConfig.Type
	if serverType == "" {
		if serverConfig.Command != "" || len(serverConfig.Args) > 0 {
			serverType = "stdio"
		} else if serverConfig.URL != "" {
			serverType = "http"
		}
	}

	// 根据服务类型选择客户端类型
	if serverType == "http" {
		// HTTP客户端
		// 准备客户端选项
		var options []transport.StreamableHTTPCOption

		// 添加自定义HTTP头
		if len(serverConfig.Headers) > 0 {
			headers := make(map[string]string)
			// 添加配置文件中的自定义头
			for key, value := range serverConfig.Headers {
				headers[key] = value
			}
			options = append(options, transport.WithHTTPHeaders(headers))
		}

		// 创建HTTP客户端
		mcpClient, err = client.NewStreamableHttpClient(serverConfig.URL, options...)
	} else if serverType == "stdio" {
		// stdio客户端
		mcpClient, err = client.NewStdioMCPClient(serverConfig.Command, nil, serverConfig.Args...)
	} else {
		// 不支持的协议
		return nil, fmt.Errorf("不支持的服务类型: %s", serverType)
	}

	if err != nil {
		return nil, fmt.Errorf("创建客户端失败: %v", err)
	}

	// 初始化客户端
	_, err = mcpClient.Initialize(ctx, mcp.InitializeRequest{
		Params: mcp.InitializeParams{
			Capabilities: mcp.ClientCapabilities{},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("初始化客户端失败: %v", err)
	}

	// 调用工具
	callResult, err := mcpClient.CallTool(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      toolName,
			Arguments: params,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("调用工具失败: %v", err)
	}

	return callResult.Result, nil
}
