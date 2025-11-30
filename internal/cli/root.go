package cli

import (
	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:   "mcp",
	Short: "MCP工具集，用于AI模型与工具的连接和通信",
	Long: `MCP（Model Context Protocol）工具集，
用于AI模型与外部工具和服务之间的通信。
支持客户端和服务器模式，提供友好的命令行界面。`,
	Version: "0.1.0",
}

func init() {
	// 添加子命令
	RootCmd.AddCommand(ClientCmd)
	RootCmd.AddCommand(ServerCmd)
}
