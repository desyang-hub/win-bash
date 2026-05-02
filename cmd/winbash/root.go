package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/win-bash/cmd/winbash/archive"
	"github.com/win-bash/cmd/winbash/config"
	"github.com/win-bash/cmd/winbash/env"
	"github.com/win-bash/cmd/winbash/file"
	"github.com/win-bash/cmd/winbash/net"
	"github.com/win-bash/cmd/winbash/proc"
	"github.com/win-bash/cmd/winbash/service"
)

var rootCmd = &cobra.Command{
	Use:   "winbash",
	Short: "Windows 批处理脚本工具集",
	Long: `win-bash 是一个 Windows 批处理脚本工具集，
用 Go 编写，提供命令行方式的批量操作能力。

优势：
  - 零依赖：编译为单个 exe，无需安装环境
  - 跨平台：同一份代码可运行在 Windows/Linux/macOS
  - 执行速度快：原生编译，比 PowerShell 解释执行快
  - 类型安全：编译时检查错误
  - 并发：goroutine 天然适合批处理任务`,
}

func Execute() error {
	rootCmd.AddCommand(file.Cmd)
	rootCmd.AddCommand(proc.Cmd)
	rootCmd.AddCommand(env.Cmd)
	rootCmd.AddCommand(service.Cmd)
	rootCmd.AddCommand(archive.Cmd)
	rootCmd.AddCommand(net.Cmd)
	rootCmd.AddCommand(config.Cmd)

	rootCmd.AddCommand(pwdCmd)

	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "显示版本信息",
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Println("win-bash", version)
		},
	})

	return rootCmd.Execute()
}
