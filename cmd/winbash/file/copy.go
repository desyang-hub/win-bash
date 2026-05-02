package file

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	copyPattern string
	copyDest    string
)

var copyCmd = &cobra.Command{
	Use:   "copy [paths...]",
	Short: "批量复制文件",
	Long:  `批量复制文件到目标目录，支持 glob 模式匹配和目录递归复制。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("至少需要一个文件/目录路径")
		}
		if copyDest == "" {
			return fmt.Errorf("--dest 目标目录不能为空")
		}

		if err := os.MkdirAll(copyDest, 0755); err != nil {
			return fmt.Errorf("创建目标目录失败: %w", err)
		}

		copied := 0
		for _, arg := range args {
			info, err := os.Stat(arg)
			if err != nil {
				printer.PrintError("访问失败 %s: %v", arg, err)
				continue
			}

			if copyPattern != "" && !info.IsDir() {
				matched, _ := filepath.Match(copyPattern, info.Name())
				if !matched {
					continue
				}
			}

			if info.IsDir() {
				// Recursive directory copy
				destDir := filepath.Join(copyDest, info.Name())
				if err := copyDir(arg, destDir); err != nil {
					printer.PrintError("复制目录 %s 失败: %v", arg, err)
					continue
				}
				copied++
				printer.PrintSuccess("复制目录 %s -> %s", arg, destDir)
			} else {
				dest := filepath.Join(copyDest, info.Name())
				if err := copyFile(arg, dest); err != nil {
					printer.PrintError("复制失败 %s: %v", arg, err)
				} else {
					printer.PrintSuccess("复制 %s -> %s", arg, dest)
					copied++
				}
			}
		}
		printer.PrintBold("完成: %d 个文件/目录已复制", copied)
		return nil
	},
}

func init() {
	copyCmd.Flags().StringVarP(&copyPattern, "pattern", "p", "", "glob 模式（如 *.bak）")
	copyCmd.Flags().StringVarP(&copyDest, "dest", "d", "", "目标目录")
	_ = copyCmd.MarkFlagRequired("dest")
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}
	return out.Sync()
}

func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())
		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}
	return nil
}
