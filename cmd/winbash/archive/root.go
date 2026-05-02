package archive

import (
	"github.com/spf13/cobra"
)

// Cmd is the "archive" subcommand group.
var Cmd = &cobra.Command{
	Use:   "archive",
	Short: "压缩解压工具",
	Long:  `压缩解压：zip 创建/解压/查看内容`,
}

func init() {
	Cmd.AddCommand(zipCmd)
	Cmd.AddCommand(unzipCmd)
	Cmd.AddCommand(listCmd)
}
