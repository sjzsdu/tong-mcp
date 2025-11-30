package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/sjzsdu/tong-mcp/internal/client"
	"github.com/sjzsdu/tong-mcp/internal/config"
	"github.com/spf13/cobra"
)

// 配置文件参数
var configPath string

var ClientCmd = &cobra.Command{
	Use:   "client",
	Short: "MCP客户端，用于调用MCP服务",
	Long: `MCP客户端，用于列出服务提供的工具、
调用工具并获取结果，以及管理MCP会话。

支持通过配置文件和命令行参数两种方式配置MCP服务。`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// 加载配置文件路径
		configPath, _ = cmd.Flags().GetString("config")
	},
}

var ClientListToolsCmd = &cobra.Command{
	Use:   "list",
	Short: "列出服务提供的所有工具",
	Long:  "列出指定MCP服务或配置文件中所有服务提供的工具及其描述。\n可以使用配置文件中的服务名称或完整URL。",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ctx := cmd.Context()

		mcpConfig, err := config.LoadMCPConfig(configPath)
		if err != nil {
			fmt.Printf("加载配置文件失败: %v\n", err)
			return
		}

		// 检查是否指定了服务名称或URL
		var specifiedServiceName string
		if len(args) > 0 {
			specifiedServiceName = args[0]
		}

		// 遍历配置文件中的所有服务器
		for serverName, serverConfig := range mcpConfig.Servers {
			// 如果指定了服务名称或URL，只显示匹配的服务
			if specifiedServiceName != "" && serverName != specifiedServiceName {
				continue
			}

			fmt.Printf("\n=== 服务器: %s ===\n", serverName)

			// 检查是否需要环境变量
			if len(serverConfig.Env) > 0 {
				fmt.Println("需要以下环境变量:")
				for envKey, envValue := range serverConfig.Env {
					// 检查环境变量是否存在
					if sysEnvValue := os.Getenv(envKey); sysEnvValue != "" {
						fmt.Printf("  - %s: 已设置（系统环境变量）\n", envKey)
					} else if envValue != "" {
						fmt.Printf("  - %s: 已设置（配置文件）\n", envKey)
					} else {
						fmt.Printf("  - %s: 未设置\n", envKey)
					}
				}
			}

			// 检查是否有自定义HTTP头
			if len(serverConfig.Headers) > 0 {
				fmt.Println("使用以下自定义HTTP头:")
				for headerKey, headerValue := range serverConfig.Headers {
					fmt.Printf("  - %s: %s\n", headerKey, headerValue)
				}
			}

			// 调用ListToolsWithConfig函数获取工具列表
			tools, err := client.ListToolsWithConfig(ctx, serverConfig)
			if err != nil {
				fmt.Printf("获取工具列表失败: %v\n", err)
				continue
			}

			if len(tools) == 0 {
				fmt.Printf("服务未提供任何工具\n")
				continue
			}

			for _, tool := range tools {
				fmt.Printf("工具名称: %s\n", tool.Name)
				fmt.Printf("描述: %s\n", tool.Description)
				if len(tool.Parameters) > 0 {
					fmt.Println("参数:")
					for _, param := range tool.Parameters {
						required := "可选"
						if param.Required {
							required = "必填"
						}
						fmt.Printf("  - %s (%s, %s): %s\n", param.Name, param.Type, required, param.Description)
					}
				}
				fmt.Println(strings.Repeat("-", 50))
			}
		}
	},
}

var ClientCallCmd = &cobra.Command{
	Use:   "call <service-name-or-url> <tool-name> [params...]",
	Short: "调用指定工具",
	Long:  "调用指定MCP服务的工具并获取结果。参数格式: key=value\n可以使用配置文件中的服务名称或完整URL。",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		ctx := cmd.Context()
		serviceIdentifier := args[0]
		toolName := args[1]
		paramArgs := args[2:]

		// 解析参数
		params := make(map[string]interface{})
		for _, arg := range paramArgs {
			// 简单的key=value解析
			for i := 0; i < len(arg); i++ {
				if arg[i] == '=' {
					key := arg[:i]
					value := arg[i+1:]
					params[key] = value
					break
				}
			}
		}

		// 尝试从配置文件中获取服务配置
		var serviceConfig *config.MCPServerConfig
		var serviceURL string

		// 加载配置文件
		mcpConfig, err := config.LoadMCPConfig(configPath)
		if err != nil {
			// 如果配置文件加载失败，假设serviceIdentifier是完整URL
			serviceURL = serviceIdentifier
		} else {
			// 检查serviceIdentifier是否是配置文件中的服务名称
			if config, exists := mcpConfig.Servers[serviceIdentifier]; exists {
				// 使用配置文件中的服务配置
				serviceConfig = &config
				serviceURL = config.URL
			} else {
				// 否则，假设serviceIdentifier是完整URL
				serviceURL = serviceIdentifier
			}
		}

		var result interface{}
		if serviceConfig != nil {
			// 使用配置文件中的服务配置调用工具
			result, err = client.CallToolWithConfig(ctx, *serviceConfig, toolName, params)
		} else {
			// 使用直接URL调用工具
			result, err = client.CallTool(ctx, serviceURL, toolName, params)
		}

		if err != nil {
			fmt.Printf("调用工具失败: %v\n", err)
			return
		}

		fmt.Printf("调用服务 %s 的工具 %s 成功\n", serviceIdentifier, toolName)
		fmt.Printf("结果: %v\n", result)
	},
}

func init() {
	// 添加全局参数
	ClientCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "指定MCP配置文件路径")

	// 添加客户端子命令
	ClientCmd.AddCommand(ClientListToolsCmd)
	ClientCmd.AddCommand(ClientCallCmd)
}
