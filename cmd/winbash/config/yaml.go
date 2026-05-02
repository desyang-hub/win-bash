package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/win-bash/pkg/printer"
)

var yamlFormat string
var yamlIndent int

var yamlCmd = &cobra.Command{
	Use:   "yaml",
	Short: "YAML 配置读写",
	Long:  `YAML 配置文件读写：read / write / delete`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		action := args[0]
		switch action {
		case "read":
			if len(args) < 2 {
				return fmt.Errorf("必须指定文件路径")
			}
			return yamlRead(args[1])
		case "write":
			if len(args) < 4 {
				return fmt.Errorf("用法: config yaml write <file> <key> <value>")
			}
			return yamlWrite(args[1], args[2], args[3])
		case "delete":
			if len(args) < 3 {
				return fmt.Errorf("用法: config yaml delete <file> <key>")
			}
			return yamlDelete(args[1], args[2])
		default:
			return fmt.Errorf("未知操作: %s (支持: read, write, delete)", action)
		}
	},
}

func init() {
	yamlCmd.Flags().StringVarP(&yamlFormat, "format", "F", "yaml", "输出格式: yaml 或 json")
	yamlCmd.Flags().IntVarP(&yamlIndent, "indent", "i", 2, "缩进空格数")
}

func yamlRead(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	var m map[string]interface{}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("YAML 解析失败: %w", err)
	}

	if yamlFormat == "json" {
		pretty, _ := json.MarshalIndent(m, "", strings.Repeat(" ", yamlIndent))
		fmt.Println(string(pretty))
	} else {
		pretty, err := yaml.Marshal(m)
		if err != nil {
			return fmt.Errorf("序列化失败: %w", err)
		}
		fmt.Println(string(pretty))
	}
	return nil
}

func yamlWrite(file, key, value string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		data = []byte("{}")
	}

	var m map[string]interface{}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("YAML 解析失败: %w", err)
	}

	m[key] = tryParseYAMLValue(value)

	pretty, err := yaml.Marshal(m)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if err := os.WriteFile(file, pretty, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	printer.PrintSuccess("已写入 %s = %s", key, value)
	return nil
}

func yamlDelete(file, key string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	var m map[string]interface{}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("YAML 解析失败: %w", err)
	}

	if _, ok := m[key]; !ok {
		return fmt.Errorf("key 不存在: %s", key)
	}

	delete(m, key)

	pretty, err := yaml.Marshal(m)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if err := os.WriteFile(file, pretty, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	printer.PrintSuccess("已删除 key: %s", key)
	return nil
}

func tryParseYAMLValue(s string) interface{} {
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err == nil {
		return n
	}
	var f float64
	if _, err := fmt.Sscanf(s, "%f", &f); err == nil {
		return f
	}
	return s
}
