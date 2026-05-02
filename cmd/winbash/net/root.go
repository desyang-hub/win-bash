package net

import (
	"github.com/spf13/cobra"
)

// Cmd is the "net" subcommand group.
var Cmd = &cobra.Command{
	Use:   "net",
	Short: "网络工具",
	Long:  `网络工具：HTTP 请求、文件下载/上传`,
}

func init() {
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(downloadCmd)
	Cmd.AddCommand(uploadCmd)
}
