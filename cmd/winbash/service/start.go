package service

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var startCmd = &cobra.Command{
	Use:   "start <name>",
	Short: "启动服务",
	Long:  `启动指定的 Windows 服务。`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return startService(args[0])
	},
}

func startService(name string) error {
	// Use sc.exe which handles service control reliably
	cmd := exec.Command("sc", "start", name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("启动服务 %s 失败: %w, 输出: %s", name, err, string(output))
	}
	printer.PrintSuccess("服务 %s 已启动", name)
	return nil
}
