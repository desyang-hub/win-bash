package net

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	getURL      string
	getHeader   []string
	getOutput   string
	getTimeout  int
)

var getCmd = &cobra.Command{
	Use:   "get <url>",
	Short: "HTTP GET 请求",
	Long:  `发送 HTTP GET 请求，支持自定义请求头和超时。`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if getURL == "" {
			if len(args) > 0 {
				getURL = args[0]
			} else {
				return fmt.Errorf("必须指定 --url 或 URL 参数")
			}
		}
		return doGET()
	},
}

func init() {
	getCmd.Flags().StringVarP(&getURL, "url", "u", "", "请求 URL")
	getCmd.Flags().StringArrayVarP(&getHeader, "header", "H", []string{}, "请求头 (可重复, 格式 Key: Value)")
	getCmd.Flags().StringVarP(&getOutput, "output", "o", "", "输出到文件")
	getCmd.Flags().IntVarP(&getTimeout, "timeout", "t", 30, "超时秒数")
}

func doGET() error {
	client := &http.Client{
		Timeout: time.Duration(getTimeout) * time.Second,
	}

	req, err := http.NewRequestWithContext(context.Background(), "GET", getURL, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	for _, h := range getHeader {
		parts := splitKV(h)
		if len(parts) == 2 {
			req.Header.Set(parts[0], parts[1])
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		printer.PrintError("请求失败: %v", err)
		return err
	}
	defer resp.Body.Close()

	statusColor := printer.Info
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		statusColor = printer.Success
	} else if resp.StatusCode >= 400 {
		statusColor = printer.Error
	}
	fmt.Printf("%s\n", statusColor(fmt.Sprintf("HTTP %d %s", resp.StatusCode, resp.Status)))

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 限制 1MB
	if err != nil {
		return fmt.Errorf("读取响应体失败: %w", err)
	}

	if len(body) >= 1<<20 {
		fmt.Printf("(响应体超过 1MB，已截断，实际大小 %d 字节)\n", resp.ContentLength)
	}

	if getOutput != "" {
		if err := os.WriteFile(getOutput, body, 0644); err != nil {
			return fmt.Errorf("写入文件失败: %w", err)
		}
		printer.PrintSuccess("响应已保存到 %s", getOutput)
	} else {
		fmt.Println(string(body))
	}

	return nil
}

func splitKV(s string) []string {
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s, ""}
}
