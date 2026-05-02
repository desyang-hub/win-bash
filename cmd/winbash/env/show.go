package env

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var envFilter string

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "显示环境变量",
	Long:  `显示当前环境变量，支持按名称过滤。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		envs := os.Environ()
		if envFilter != "" {
			filtered := make([]string, 0)
			for _, e := range envs {
				idx := strings.Index(e, "=")
				if idx < 0 {
					continue
				}
				name := e[:idx]
				if matchGlob(name, envFilter) {
					filtered = append(filtered, e)
				}
			}
			envs = filtered
		}
		if len(envs) == 0 {
			fmt.Println("未找到匹配的环境变量")
			return nil
		}
		for _, e := range envs {
			idx := strings.Index(e, "=")
			if idx < 0 {
				fmt.Println(e)
			} else {
				fmt.Printf("%-30s %s\n", e[:idx], e[idx+1:])
			}
		}
		fmt.Printf("\n共 %d 个环境变量\n", len(envs))
		return nil
	},
}

func init() {
	showCmd.Flags().StringVarP(&envFilter, "filter", "f", "", "名称过滤（glob 模式）")
}
