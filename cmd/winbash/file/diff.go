package file

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff <dir1> <dir2>",
	Short: "对比两个目录",
	Long:  `对比两个目录的文件差异，输出新增、修改、删除的文件列表。`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		hashes1, err := hashDir(args[0])
		if err != nil {
			return fmt.Errorf("扫描目录 %s 失败: %w", args[0], err)
		}
		hashes2, err := hashDir(args[1])
		if err != nil {
			return fmt.Errorf("扫描目录 %s 失败: %w", args[1], err)
		}

		// Find new and changed files
		newFiles := make([]string, 0)
		changedFiles := make([]string, 0)
		for rel, hash2 := range hashes2 {
			hash1, ok := hashes1[rel]
			if !ok {
				newFiles = append(newFiles, rel)
			} else if hash1 != hash2 {
				changedFiles = append(changedFiles, rel)
			}
		}

		// Find deleted files
		deletedFiles := make([]string, 0)
		for rel := range hashes1 {
			if _, ok := hashes2[rel]; !ok {
				deletedFiles = append(deletedFiles, rel)
			}
		}

		fmt.Println()
		if len(newFiles) > 0 {
			color.New(color.FgGreen).Println("=== 新增文件 ===")
			for _, f := range newFiles {
				color.New(color.FgGreen).Printf("  + %s\n", f)
			}
		}
		if len(changedFiles) > 0 {
			color.New(color.FgYellow).Println("=== 修改文件 ===")
			for _, f := range changedFiles {
				color.New(color.FgYellow).Printf("  ~ %s\n", f)
			}
		}
		if len(deletedFiles) > 0 {
			color.New(color.FgRed).Println("=== 删除文件 ===")
			for _, f := range deletedFiles {
				color.New(color.FgRed).Printf("  - %s\n", f)
			}
		}
		if len(newFiles) == 0 && len(changedFiles) == 0 && len(deletedFiles) == 0 {
			color.New(color.FgGreen).Println("两个目录完全一致")
		}
		return nil
	},
}

func hashDir(dir string) (map[string]string, error) {
	hashes := make(map[string]string)
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		h, err := hashFile(path)
		if err != nil {
			return err
		}
		hashes[rel] = h
		return nil
	})
	return hashes, err
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
