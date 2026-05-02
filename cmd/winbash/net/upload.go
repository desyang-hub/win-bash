package net

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/cheggaaa/pb/v3"
	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	uploadURL     string
	uploadFile    string
	uploadKey     string
	uploadTimeout int
)

var uploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "文件上传",
	Long:  `上传文件到远程服务器（multipart/form-data）。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if uploadURL == "" {
			return fmt.Errorf("必须指定 --url")
		}
		if uploadFile == "" {
			return fmt.Errorf("必须指定 --file")
		}
		return doUpload()
	},
}

func init() {
	uploadCmd.Flags().StringVarP(&uploadURL, "url", "u", "", "上传 URL")
	uploadCmd.Flags().StringVarP(&uploadFile, "file", "f", "", "要上传的文件")
	uploadCmd.Flags().StringVarP(&uploadKey, "form-key", "k", "file", "表单字段名")
	uploadCmd.Flags().IntVarP(&uploadTimeout, "timeout", "t", 30, "超时秒数")
}

func doUpload() error {
	file, err := os.Open(uploadFile)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)

	fw, err := mw.CreateFormFile(uploadKey, filepath.Base(uploadFile))
	if err != nil {
		pw.Close()
		return fmt.Errorf("创建表单字段失败: %w", err)
	}

	bar := pb.New(int(info.Size()))
	bar.Start()

	// 在 goroutine 中写入 multipart 数据
	go func() {
		defer pw.Close()
		defer mw.Close()
		io.Copy(&barWriter{bar, fw}, file)
	}()

	req, _ := http.NewRequest("POST", uploadURL, pr)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	client := &http.Client{Timeout: time.Duration(uploadTimeout) * time.Second}
	resp, err := client.Do(req)
	bar.Finish()

	if err != nil {
		return fmt.Errorf("上传失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		printer.PrintSuccess("上传成功: %s (%s)", uploadFile, formatBytes(info.Size()))
	} else {
		printer.PrintError("上传失败: HTTP %d", resp.StatusCode)
	}

	return nil
}
