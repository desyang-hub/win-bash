package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/cheggaaa/pb/v3"
	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	zipOutput    string
	zipRecursive bool
)

var zipCmd = &cobra.Command{
	Use:   "zip [files/dirs...] --output <file.zip>",
	Short: "压缩文件",
	Long:  `将文件或目录压缩为 zip 包。支持递归压缩目录。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if zipOutput == "" {
			return fmt.Errorf("--output 输出路径不能为空")
		}
		if len(args) == 0 {
			return fmt.Errorf("至少需要一个文件或目录")
		}
		return zipFiles(args, zipOutput, zipRecursive)
	},
}

func init() {
	zipCmd.Flags().StringVarP(&zipOutput, "output", "o", "", "输出 zip 文件路径")
	zipCmd.Flags().BoolVarP(&zipRecursive, "recursive", "r", true, "递归压缩目录")
	_ = zipCmd.MarkFlagRequired("output")
}

func zipFiles(paths []string, output string, recursive bool) error {
	f, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("创建 zip 文件失败: %w", err)
	}
	defer f.Close()

	zipWriter := zip.NewWriter(f)
	defer zipWriter.Close()

	totalFiles := 0
	for _, path := range paths {
		count, err := countEntries(path, recursive)
		if err != nil {
			printer.PrintWarning("统计 %s 失败: %v", path, err)
			continue
		}
		totalFiles += count
	}

	bar := pb.New(totalFiles).SetTemplate(pb.Simple)
	bar.Start()

	for _, path := range paths {
		if err := addPathToZip(zipWriter, path, "", recursive, bar); err != nil {
			printer.PrintError("压缩 %s 失败: %v", path, err)
		}
	}

	bar.Finish()
	printer.PrintSuccess("压缩完成: %s (%d 个文件)", output, totalFiles)
	return nil
}

func countEntries(path string, recursive bool) (int, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if !info.IsDir() {
		return 1, nil
	}
	if !recursive {
		entries, err := os.ReadDir(path)
		if err != nil {
			return 0, err
		}
		return len(entries), nil
	}
	count := 0
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			count++
		}
		return nil
	})
	return count, nil
}

func addPathToZip(w *zip.Writer, path, prefix string, recursive bool, bar *pb.ProgressBar) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return addFileToZip(w, path, prefix, bar)
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		entryPath := filepath.Join(path, entry.Name())
		entryPrefix := prefix + entry.Name() + "/"
		if entry.IsDir() {
			if recursive {
				if err := addPathToZip(w, entryPath, entryPrefix, true, bar); err != nil {
					return err
				}
			}
		} else {
			if err := addFileToZip(w, entryPath, entryPrefix, bar); err != nil {
				return err
			}
		}
	}
	return nil
}

func addFileToZip(w *zip.Writer, path, prefix string, bar *pb.ProgressBar) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}

	rel := prefix + filepath.Base(path)
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = rel
	header.Method = zip.Deflate

	writer, err := w.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, f)
	bar.Increment()
	return err
}
