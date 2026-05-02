package env

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/registry"

	"github.com/win-bash/pkg/printer"
)

var envScope string

var setCmd = &cobra.Command{
	Use:   "set <KEY> <VALUE>",
	Short: "设置环境变量",
	Long:  `设置环境变量到注册表（user 或 system 级别），新终端生效。`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]
		if envScope == "" {
			envScope = "user"
		}
		if envScope != "user" && envScope != "system" {
			return fmt.Errorf("scope 只能是 user 或 system")
		}
		if err := setEnvVar(key, value, envScope); err != nil {
			return err
		}
		printer.PrintSuccess("环境变量 %s = %s 已设置 (%s 级别)", key, value, envScope)
		return nil
	},
}

func init() {
	setCmd.Flags().StringVarP(&envScope, "scope", "s", "user", "作用范围: user 或 system")
}

func setEnvVar(name, value, scope string) error {
	var (
		k   registry.Key
		err error
	)

	if scope == "system" {
		k, err = registry.OpenKey(registry.LOCAL_MACHINE,
			`SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, registry.SET_VALUE)
	} else {
		k, err = registry.OpenKey(registry.CURRENT_USER,
			`Environment`, registry.SET_VALUE)
	}
	if err != nil {
		return fmt.Errorf("打开注册表失败: %w", err)
	}
	defer k.Close()

	// Read existing value to append or replace
	oldValue, _, err := k.GetStringValue(name)
	if err == nil && oldValue != "" {
		value = oldValue + ";" + value
		value = dedupEnvValue(value)
	}

	return k.SetStringValue(name, value)
}

func dedupEnvValue(s string) string {
	parts := strings.Split(s, ";")
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && !seen[p] {
			seen[p] = true
			result = append(result, p)
		}
	}
	return strings.Join(result, ";")
}

func matchGlob(name, pattern string) bool {
	pattern = strings.ToLower(pattern)
	name = strings.ToLower(name)
	if pattern == "*" {
		return true
	}
	if strings.Contains(pattern, "*") {
		parts := strings.Split(pattern, "*")
		if len(parts) == 2 {
			return strings.HasPrefix(name, parts[0]) && strings.HasSuffix(name, parts[1])
		}
	}
	return name == pattern
}
