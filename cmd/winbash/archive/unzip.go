package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cheggaaa/pb/v3"
	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var unzipTarget string

var unzipCmd = &cobra.Command{
	Use:   "unzip <file.zip> [--target <dir>]",
	Short: "解压文件",
	Long:  `解压 zip 文件到目标目录。`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return unzipFile(args[0])
	},
}

func init() {
	unzipCmd.Flags().StringVarP(&unzipTarget, "target", "t", "", "目标目录（默认为当前目录）")
}

func unzipFile(zipPath string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("打开 zip 文件失败: %w", err)
	}
	defer r.Close()

	if unzipTarget == "" {
		unzipTarget = "."
	}
	if err := os.MkdirAll(unzipTarget, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	bar := pb.New(len(r.File)).SetTemplate(pb.Simple)
	bar.Start()

	decoded := 0
	for _, f := range r.File {
		targetPath := filepath.Join(unzipTarget, f.Name)

		// Prevent path traversal attacks
		if !strings.HasPrefix(targetPath, filepath.Clean(unzipTarget)+string(os.PathSeparator)) &&
			targetPath != filepath.Clean(unzipTarget) {
			printer.PrintWarning("跳过危险路径: %s", f.Name)
			bar.Increment()
			continue
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(targetPath, 0755)
			bar.Increment()
			continue
		}

		if err := extractFile(r, f, targetPath); err != nil {
			printer.PrintError("解压 %s 失败: %v", f.Name, err)
		} else {
			bar.Increment()
			decoded++
		}
	}

	bar.Finish()
	printer.PrintSuccess("解压完成: %d/%d 个文件 -> %s", decoded, len(r.File), unzipTarget)
	return nil
}

func extractFile(r *zip.ReadCloser, f *zip.File, targetPath string) error {
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}

	dst, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	_, err = io.Copy(dst, src)
	return err
}
