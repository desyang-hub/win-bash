package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var pwdCmd = &cobra.Command{
	Use:   "pwd",
	Short: "显示当前工作目录",
	Long:  `显示当前工作目录，路径使用 Linux 风格的正斜杠分隔（/）。`,
	Run: func(_ *cobra.Command, _ []string) {
		dir, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "pwd: 获取路径失败: %v\n", err)
			os.Exit(1)
		}
		// 将 Windows 反斜杠转为正斜杠
		fmt.Print(filepath.ToSlash(dir))
	},
}
