package net

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/cheggaaa/pb/v3"
	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	downloadURL     string
	downloadOut     string
	downloadTimeout int
)

var downloadCmd = &cobra.Command{
	Use:   "download <url>",
	Short: "文件下载",
	Long:  `下载远程文件到本地，支持进度条显示和断点续传。`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if downloadURL == "" {
			if len(args) > 0 {
				downloadURL = args[0]
			} else {
				return fmt.Errorf("必须指定 --url 或 URL 参数")
			}
		}
		return doDownload()
	},
}

func init() {
	downloadCmd.Flags().StringVarP(&downloadURL, "url", "u", "", "下载 URL")
	downloadCmd.Flags().StringVarP(&downloadOut, "output", "o", "", "输出路径（默认当前目录）")
	downloadCmd.Flags().IntVarP(&downloadTimeout, "timeout", "t", 30, "超时秒数")
}

func doDownload() error {
	client := &http.Client{
		Timeout: time.Duration(downloadTimeout) * time.Second,
	}

	req, err := http.NewRequestWithContext(context.Background(), "GET", downloadURL, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	// 断点续传: 检查已有文件
	var resumeOffset int64
	outputPath := downloadOut
	if outputPath == "" {
		outputPath = filepath.Base(downloadURL)
	}
	if info, err := os.Stat(outputPath); err == nil {
		resumeOffset = info.Size()
		if resumeOffset > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", resumeOffset))
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 206 {
		resumeOffset = 0
	}
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		return fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}

	totalSize := resp.ContentLength
	if totalSize < 0 {
		return streamDownload(resp, outputPath)
	}

	f, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}

	bar := pb.New(int(totalSize))
	bar.Start()

	written, err := io.Copy(&barWriter{bar, f}, resp.Body)
	f.Close()
	bar.Finish()

	if err != nil {
		os.Remove(outputPath)
		return fmt.Errorf("写入文件失败: %w", err)
	}

	printer.PrintSuccess("下载完成: %s (%s)", outputPath, formatBytes(written))
	return nil
}

func streamDownload(resp *http.Response, outputPath string) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}

	bar := pb.New(0)
	bar.Start()

	written, err := io.Copy(&barWriter{bar, f}, resp.Body)
	f.Close()
	bar.Finish()

	if err != nil {
		os.Remove(outputPath)
		return fmt.Errorf("写入文件失败: %w", err)
	}

	printer.PrintSuccess("下载完成: %s (%s)", outputPath, formatBytes(written))
	return nil
}

// barWriter wraps an io.Writer to update a progress bar.
type barWriter struct {
	bar *pb.ProgressBar
	w   io.Writer
}

func (bw *barWriter) Write(p []byte) (int, error) {
	n, err := bw.w.Write(p)
	bw.bar.Add(n)
	return n, err
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
