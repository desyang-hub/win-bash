package file

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	renamePattern string
	renameReplace []string
	renameDryRun  bool
)

var renameCmd = &cobra.Command{
	Use:   "rename [paths...]",
	Short: "批量重命名文件",
	Long: `批量重命名文件，支持 glob 模式匹配和多组替换。

示例:
  winbash file rename --pattern "*.jpg" --replace "IMG_" "DSC_" *.jpg
  winbash file rename --pattern "*.txt" --replace "old" "new" --replace "foo" "bar"
  winbash file rename --pattern "*.log" --replace "2024" "2025" --dry-run`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("至少需要一个文件路径")
		}
		if len(renameReplace) == 0 || len(renameReplace)%2 != 0 {
			return fmt.Errorf("--replace 需要提供成对的 old:new 参数，数量必须为偶数")
		}

		replacements := make(map[string]string)
		for i := 0; i < len(renameReplace); i += 2 {
			replacements[renameReplace[i]] = renameReplace[i+1]
		}

		renamed := 0
		skipped := 0
		for _, arg := range args {
			matches, err := filepath.Glob(arg)
			if err != nil {
				return fmt.Errorf("glob 匹配失败 %s: %w", arg, err)
			}
			for _, match := range matches {
				newName := renameFile(match, renamePattern, replacements)
				if newName == "" {
					skipped++
					continue
				}
				if newName == match {
					skipped++
					continue
				}
				if renameDryRun {
					printer.PrintInfo("[dry-run] %s -> %s", match, newName)
					renamed++
					continue
				}
				if err := os.Rename(match, newName); err != nil {
					printer.PrintError("重命名失败 %s: %v", match, err)
				} else {
					printer.PrintSuccess("重命名 %s -> %s", match, newName)
					renamed++
				}
			}
		}
		printer.PrintBold("完成: %d 个重命名, %d 个跳过", renamed, skipped)
		return nil
	},
}

func init() {
	renameCmd.Flags().StringVarP(&renamePattern, "pattern", "p", "", "glob 模式（如 *.jpg）")
	renameCmd.Flags().StringSliceVar(&renameReplace, "replace", []string{}, "替换对 old:new（可多次指定）")
	renameCmd.Flags().BoolVarP(&renameDryRun, "dry-run", "n", false, "预览但不实际执行")
	_ = renameCmd.MarkFlagRequired("replace")
}

func renameFile(path, pattern string, replacements map[string]string) string {
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	name := base[:len(base)-len(ext)]

	if pattern != "" {
		matched, _ := filepath.Match(pattern, base)
		if !matched {
			return ""
		}
	}

	for old, new := range replacements {
		name = strings.ReplaceAll(name, old, new)
	}

	return filepath.Join(dir, name+ext)
}
