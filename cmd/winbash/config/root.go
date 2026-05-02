package config

import (
	"github.com/spf13/cobra"
)

// Cmd is the "config" subcommand group.
var Cmd = &cobra.Command{
	Use:   "config",
	Short: "配置管理",
	Long:  `配置管理：JSON/YAML 读写`,
}

func init() {
	Cmd.AddCommand(jsonCmd)
	Cmd.AddCommand(yamlCmd)
}
