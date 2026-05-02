package archive

import (
	"archive/zip"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var listCmd = &cobra.Command{
	Use:   "list <file.zip>",
	Short: "查看压缩包内容",
	Long:  `列出 zip 压缩包内的文件信息。`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return listZipContents(args[0])
	},
}

func listZipContents(zipPath string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("打开 zip 文件失败: %w", err)
	}
	defer r.Close()

	if len(r.File) == 0 {
		printer.PrintInfo("压缩包为空")
		return nil
	}

	fmt.Printf("%-50s %-10s %s\n", "文件名", "大小", "修改时间")
	fmt.Println("-"+repeat("-", 49), "-"+repeat("-", 9), "-"+repeat("-", 20))

	totalSize := uint64(0)
	for _, f := range r.File {
		fmt.Printf("%-50s %-10d %s\n", f.Name, f.UncompressedSize64, f.Modified.Format("2006-01-02 15:04:05"))
		totalSize += f.UncompressedSize64
	}

	fmt.Printf("\n共 %d 个文件, 总计 %.2f MB\n", len(r.File), float64(totalSize)/1024/1024)
	return nil
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}
