package file

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	movePattern string
	moveDest    string
)

var moveCmd = &cobra.Command{
	Use:   "move [paths...]",
	Short: "批量移动文件",
	Long:  `批量移动文件到目标目录，支持 glob 模式匹配。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("至少需要一个文件路径")
		}
		if moveDest == "" {
			return fmt.Errorf("--dest 目标目录不能为空")
		}

		// Ensure destination directory exists
		if err := os.MkdirAll(moveDest, 0755); err != nil {
			return fmt.Errorf("创建目标目录失败: %w", err)
		}

		moved := 0
		for _, arg := range args {
			matches, err := filepath.Glob(arg)
			if err != nil {
				return fmt.Errorf("glob 匹配失败 %s: %w", arg, err)
			}
			for _, match := range matches {
				if movePattern != "" {
					matched, _ := filepath.Match(movePattern, filepath.Base(match))
					if !matched {
						continue
					}
				}
				dest := filepath.Join(moveDest, filepath.Base(match))
				if err := os.Rename(match, dest); err != nil {
					printer.PrintError("移动失败 %s: %v", match, err)
				} else {
					printer.PrintSuccess("移动 %s -> %s", match, dest)
					moved++
				}
			}
		}
		printer.PrintBold("完成: %d 个文件已移动", moved)
		return nil
	},
}

func init() {
	moveCmd.Flags().StringVarP(&movePattern, "pattern", "p", "", "glob 模式（如 *.log）")
	moveCmd.Flags().StringVarP(&moveDest, "dest", "d", "", "目标目录")
	_ = moveCmd.MarkFlagRequired("dest")
}
