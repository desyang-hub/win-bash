package env

import (
	"github.com/spf13/cobra"
)

// Cmd is the "env" subcommand group.
var Cmd = &cobra.Command{
	Use:   "env",
	Short: "环境变量管理",
	Long:  `环境变量管理：查看、设置用户级或系统级环境变量`,
}

func init() {
	Cmd.AddCommand(showCmd)
	Cmd.AddCommand(setCmd)
}
