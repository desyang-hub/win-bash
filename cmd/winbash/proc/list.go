package proc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var (
	procFilter string
	procFormat string
)

type ProcessInfo struct {
	PID    int    `json:"pid"`
	Name   string `json:"name"`
	Status string `json:"status,omitempty"`
	Image  string `json:"image,omitempty"`
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "列出进程",
	Long:  `列出当前所有进程，支持按名称过滤。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		processes, err := listProcesses()
		if err != nil {
			return fmt.Errorf("获取进程列表失败: %w", err)
		}

		if procFilter != "" {
			filtered := make([]ProcessInfo, 0)
			for _, p := range processes {
				if strings.Contains(strings.ToLower(p.Name), strings.ToLower(procFilter)) ||
					strings.Contains(strings.ToLower(p.Image), strings.ToLower(procFilter)) {
					filtered = append(filtered, p)
				}
			}
			processes = filtered
		}

		if procFormat == "json" {
			if len(processes) == 0 {
				fmt.Println("[]")
				return nil
			}
			data, _ := json.MarshalIndent(processes, "", "  ")
			fmt.Println(string(data))
			return nil
		}

		if len(processes) == 0 {
			fmt.Println("未找到进程")
			return nil
		}

		fmt.Printf("%-8s %-30s %s\n", "PID", "名称", "状态")
		fmt.Println("---", "-"+repeat("----", 29), "-"+repeat("-", 20))
		for _, p := range processes {
			fmt.Printf("%-8d %-30s %s\n", p.PID, p.Name, p.Status)
		}
		fmt.Printf("\n共 %d 个进程\n", len(processes))
		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&procFilter, "filter", "f", "", "按名称过滤（子串匹配）")
	listCmd.Flags().StringVarP(&procFormat, "format", "F", "table", "输出格式: table 或 json")
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}

func listProcesses() ([]ProcessInfo, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"[System.Diagnostics.Process]::GetProcesses() | ForEach-Object { $_.Id; $_.ProcessName }")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("获取进程列表失败: %w", err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	var processes []ProcessInfo

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		pid, err := strconv.Atoi(line)
		if err != nil {
			// It's a process name
			if len(processes) > 0 {
				processes[len(processes)-1].Name = line
				processes[len(processes)-1].Status = "running"
			}
			continue
		}
		// It's a PID, add placeholder
		processes = append(processes, ProcessInfo{PID: pid})
	}

	return processes, nil
}
