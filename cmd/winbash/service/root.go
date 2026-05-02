package service

import (
	"github.com/spf13/cobra"
)

// Cmd is the "service" subcommand group.
var Cmd = &cobra.Command{
	Use:   "service",
	Short: "Windows 服务管理",
	Long:  `Windows 服务管理：列出、启动、停止服务`,
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(startCmd)
	Cmd.AddCommand(stopCmd)
}
