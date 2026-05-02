package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	jsonFormat string
	jsonIndent int
)

var jsonCmd = &cobra.Command{
	Use:   "json",
	Short: "JSON 配置读写",
	Long:  `JSON 配置文件读写：read / write / delete`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		action := args[0]
		switch action {
		case "read":
			if len(args) < 2 {
				return fmt.Errorf("必须指定文件路径")
			}
			return jsonRead(args[1])
		case "write":
			if len(args) < 4 {
				return fmt.Errorf("用法: config json write <file> <key> <value>")
			}
			return jsonWrite(args[1], args[2], args[3])
		case "delete":
			if len(args) < 3 {
				return fmt.Errorf("用法: config json delete <file> <key>")
			}
			return jsonDelete(args[1], args[2])
		default:
			return fmt.Errorf("未知操作: %s (支持: read, write, delete)", action)
		}
	},
}

func init() {
	jsonCmd.Flags().StringVarP(&jsonFormat, "format", "F", "json", "输出格式: json 或 table")
	jsonCmd.Flags().IntVarP(&jsonIndent, "indent", "i", 2, "缩进空格数")
}

func jsonRead(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	var raw json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("JSON 解析失败: %w", err)
	}

	if jsonFormat == "table" {
		printTable(raw)
	} else {
		pretty, err := json.MarshalIndent(json.RawMessage(raw), "", strings.Repeat(" ", jsonIndent))
		if err != nil {
			return fmt.Errorf("格式化失败: %w", err)
		}
		fmt.Println(string(pretty))
	}
	return nil
}

func jsonWrite(file, key, value string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		// 文件不存在则创建空对象
		data = []byte("{}")
	}

	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("JSON 解析失败: %w", err)
	}

	// 扁平 key 写入
	m[key] = tryParseJSONValue(value)

	pretty, err := json.MarshalIndent(m, "", strings.Repeat(" ", jsonIndent))
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if err := os.WriteFile(file, append(pretty, '\n'), 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	printer.PrintSuccess("已写入 %s = %s", key, value)
	return nil
}

func jsonDelete(file, key string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("JSON 解析失败: %w", err)
	}

	if _, ok := m[key]; !ok {
		return fmt.Errorf("key 不存在: %s", key)
	}

	delete(m, key)

	pretty, err := json.MarshalIndent(m, "", strings.Repeat(" ", jsonIndent))
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if err := os.WriteFile(file, append(pretty, '\n'), 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	printer.PrintSuccess("已删除 key: %s", key)
	return nil
}

func tryParseJSONValue(s string) interface{} {
	// 尝试解析为数字
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err == nil {
		return n
	}
	var f float64
	if _, err := fmt.Sscanf(s, "%f", &f); err == nil {
		return f
	}
	// true/false 布尔值
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	return s
}

func printTable(raw json.RawMessage) {
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		fmt.Println(string(raw))
		return
	}
	fmt.Printf("%-20s %-10s\n", "Key", "Value")
	fmt.Println("-" + strings.Repeat("-", 19) + "-" + strings.Repeat("-", 9))
	for k, v := range m {
		fmt.Printf("%-20s %-10v\n", k, v)
	}
}
