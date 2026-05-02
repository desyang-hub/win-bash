package file

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	rmForce   bool
	rmRecursive bool
	rmVerbose bool
)

var rmCmd = &cobra.Command{
	Use:   "rm [paths...]",
	Short: "删除文件或目录",
	Long:  `删除文件或目录，类似 Linux rm。默认交互确认，-f 强制不提示，-r 递归删除目录。`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		deleted := 0
		for _, path := range args {
			if err := rm(path, 0); err != nil {
				printer.PrintError("删除失败 %s: %v", path, err)
			} else {
				deleted++
			}
		}
		printer.PrintBold("完成: %d 个文件/目录已删除", deleted)
		return nil
	},
}

func init() {
	rmCmd.Flags().BoolVarP(&rmForce, "force", "f", false, "强制删除，不提示确认")
	rmCmd.Flags().BoolVarP(&rmRecursive, "recursive", "r", false, "递归删除目录及其内容")
	rmCmd.Flags().BoolVarP(&rmVerbose, "verbose", "v", false, "详细显示删除过程")
}

func rm(path string, depth int) error {
	info, err := os.Stat(path)
	if err != nil {
		// 文件不存在
		if rmForce {
			if rmVerbose {
				fmt.Fprintf(os.Stderr, "rm: %s: 文件不存在，忽略\n", path)
			}
			return nil
		}
		return fmt.Errorf("文件不存在: %s", path)
	}

	// 如果是目录
	if info.IsDir() {
		if !rmRecursive && !rmForce {
			prompt := fmt.Sprintf("rm: 删除目录 %s 及其内容? [y/N] ", path)
			if !confirm(prompt) {
				return fmt.Errorf("用户取消")
			}
		}

		return rmDir(path)
	}

	// 文件
	if !rmForce {
		prompt := fmt.Sprintf("rm: 删除文件 %s? [y/N] ", path)
		if !confirm(prompt) {
			return fmt.Errorf("用户取消")
		}
	}

	if err := os.Remove(path); err != nil {
		return fmt.Errorf("删除失败: %w", err)
	}

	if rmVerbose {
		fmt.Fprintf(os.Stderr, "rm: 已删除 %s\n", path)
	} else {
		printer.PrintSuccess("已删除 %s", path)
	}
	return nil
}

func rmDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	// 先删除子内容
	for _, entry := range entries {
		entryPath := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			// 跳过 . 和 ..
			if entry.Name() == "." || entry.Name() == ".." {
				continue
			}
			if err := rm(entryPath, 1); err != nil {
				if rmForce {
					continue
				}
				return err
			}
		} else {
			if err := rm(entryPath, 1); err != nil {
				if rmForce {
					continue
				}
				return err
			}
		}
	}

	// 删除空目录
	if err := os.Remove(dir); err != nil {
		return fmt.Errorf("删除目录 %s 失败: %w", dir, err)
	}

	if rmVerbose {
		fmt.Fprintf(os.Stderr, "rm: 已删除目录 %s\n", dir)
	} else {
		printer.PrintSuccess("已删除目录 %s", dir)
	}
	return nil
}

func confirm(prompt string) bool {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		resp := strings.TrimSpace(strings.ToLower(scanner.Text()))
		return resp == "y" || resp == "yes"
	}
	return false
}
