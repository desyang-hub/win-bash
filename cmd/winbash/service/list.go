package service

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

var (
	serviceFilter string
	serviceState  string
	serviceFormat string
)

type ServiceInfo struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	State       string `json:"state"`
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "列出服务",
	Long:  `列出 Windows 服务，支持按名称过滤和状态筛选。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		services, err := listServices()
		if err != nil {
			return fmt.Errorf("获取服务列表失败: %w", err)
		}

		if serviceFilter != "" {
			filtered := make([]ServiceInfo, 0)
			for _, s := range services {
				if strings.Contains(strings.ToLower(s.Name), strings.ToLower(serviceFilter)) ||
					strings.Contains(strings.ToLower(s.DisplayName), strings.ToLower(serviceFilter)) {
					filtered = append(filtered, s)
				}
			}
			services = filtered
		}

		if serviceState != "" {
			filtered := make([]ServiceInfo, 0)
			for _, s := range services {
				if s.State == serviceState {
					filtered = append(filtered, s)
				}
			}
			services = filtered
		}

		if serviceFormat == "json" {
			if len(services) == 0 {
				fmt.Println("[]")
				return nil
			}
			data, _ := json.MarshalIndent(services, "", "  ")
			fmt.Println(string(data))
			return nil
		}

		if len(services) == 0 {
			fmt.Println("未找到服务")
			return nil
		}

		fmt.Printf("%-30s %-40s %-12s\n", "名称", "显示名称", "状态")
		fmt.Println("-"+repeat("-", 29), "-"+repeat("-", 39), "-"+repeat("-", 11))
		for _, s := range services {
			fmt.Printf("%-30s %-40s %-12s\n", s.Name, s.DisplayName, s.State)
		}
		fmt.Printf("\n共 %d 个服务\n", len(services))
		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&serviceFilter, "filter", "f", "", "按名称过滤（子串匹配）")
	listCmd.Flags().StringVarP(&serviceState, "state", "s", "", "状态过滤: running / stopped / all")
	listCmd.Flags().StringVarP(&serviceFormat, "format", "F", "table", "输出格式: table 或 json")
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}

func listServices() ([]ServiceInfo, error) {
	// Use Get-Service which provides reliable service enumeration
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"Get-Service | Select-Object Name, DisplayName, Status | ConvertTo-Csv -NoTypeInformation")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("获取服务列表失败: %w", err)
	}

	reader := csv.NewReader(strings.NewReader(string(output)))
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("解析服务列表失败: %w", err)
	}

	var services []ServiceInfo
	for i, record := range records {
		if i == 0 {
			continue // skip header
		}
		if len(record) < 3 {
			continue
		}
		name := strings.Trim(record[0], "\"")
		display := strings.Trim(record[1], "\"")
		state := strings.Trim(record[2], "\"")
		if name == "" {
			continue
		}
		services = append(services, ServiceInfo{
			Name:        name,
			DisplayName: display,
			State:       state,
		})
	}

	return services, nil
}
