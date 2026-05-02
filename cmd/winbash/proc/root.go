package proc

import (
	"github.com/spf13/cobra"
)

// Cmd is the "proc" subcommand group.
var Cmd = &cobra.Command{
	Use:   "proc",
	Short: "进程管理",
	Long:  `进程管理：列出、终止进程`,
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(killCmd)
}
