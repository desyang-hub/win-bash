package file

import (
	"github.com/spf13/cobra"
)

// Cmd is the "file" subcommand group.
var Cmd = &cobra.Command{
	Use:   "file",
	Short: "文件批量操作",
	Long:  `文件批量操作：重命名、移动、复制、搜索、目录对比、删除`,
}

func init() {
	Cmd.AddCommand(renameCmd)
	Cmd.AddCommand(moveCmd)
	Cmd.AddCommand(copyCmd)
	Cmd.AddCommand(searchCmd)
	Cmd.AddCommand(diffCmd)
	Cmd.AddCommand(rmCmd)
}
