package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// MCPServer 表示MCP服务器
type MCPServer struct {
	mcpServer *server.MCPServer
}

// NewMCPServer 创建一个新的MCP服务器
func NewMCPServer(name, version string) *MCPServer {
	s := server.NewMCPServer(
		name,
		version,
		server.WithToolCapabilities(true),
	)

	// 添加默认工具
	addDefaultTools(s)

	return &MCPServer{
		mcpServer: s,
	}
}

// addDefaultTools 添加默认工具
func addDefaultTools(s *server.MCPServer) {
	// 添加hello_world工具
	helloTool := mcp.NewTool("hello_world",
		mcp.WithDescription("Say hello to someone"),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Name of the person to greet"),
		),
	)

	s.AddTool(helloTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// 解析参数
		args := request.GetArguments()
		name, ok := args["name"].(string)
		if !ok {
			return nil, fmt.Errorf("参数name必须是字符串类型")
		}

		return &mcp.CallToolResult{
			StructuredContent: map[string]interface{}{
				"message": fmt.Sprintf("Hello, %s!", name),
			},
		}, nil
	})

	// 添加calculate工具
	calculateTool := mcp.NewTool("calculate",
		mcp.WithDescription("Perform a calculation"),
		mcp.WithNumber("a",
			mcp.Required(),
			mcp.Description("First number"),
		),
		mcp.WithNumber("b",
			mcp.Required(),
			mcp.Description("Second number"),
		),
		mcp.WithString("operation",
			mcp.Required(),
			mcp.Description("Operation to perform (add, subtract, multiply, divide)"),
		),
	)

	s.AddTool(calculateTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// 解析参数
		args := request.GetArguments()
		a, ok := args["a"].(float64)
		if !ok {
			return nil, fmt.Errorf("参数a必须是数字类型")
		}

		b, ok := args["b"].(float64)
		if !ok {
			return nil, fmt.Errorf("参数b必须是数字类型")
		}

		operation, ok := args["operation"].(string)
		if !ok {
			return nil, fmt.Errorf("参数operation必须是字符串类型")
		}

		// 执行计算
		var result float64
		switch operation {
		case "add":
			result = a + b
		case "subtract":
			result = a - b
		case "multiply":
			result = a * b
		case "divide":
			if b == 0 {
				return nil, fmt.Errorf("除数不能为零")
			}
			result = a / b
		default:
			return nil, fmt.Errorf("不支持的操作: %s", operation)
		}

		return &mcp.CallToolResult{
		StructuredContent: map[string]interface{}{
			"result": result,
		},
	}, nil
	})
}

// StartHTTP 启动HTTP服务器
func (s *MCPServer) StartHTTP(addr string) error {
	// 创建StreamableHTTP服务器
	streamableServer := server.NewStreamableHTTPServer(s.mcpServer)

	// 创建HTTP服务器
	httpServer := &http.Server{
		Addr:    addr,
		Handler: streamableServer,
	}

	// 启动服务器
	go func() {
		fmt.Printf("MCP HTTP服务器启动，监听地址: %s\n", addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("HTTP服务器启动失败: %v\n", err)
			os.Exit(1)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// 关闭服务器
	fmt.Println("正在关闭MCP服务器...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("服务器关闭失败: %v", err)
	}

	fmt.Println("MCP服务器已关闭")
	return nil
}
