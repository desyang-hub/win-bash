package service

import (
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var serviceStopTimeout int

var stopCmd = &cobra.Command{
	Use:   "stop <name>",
	Short: "停止服务",
	Long:  `停止指定的 Windows 服务。`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return stopService(args[0])
	},
}

func init() {
	stopCmd.Flags().IntVarP(&serviceStopTimeout, "timeout", "t", 30, "等待超时秒数")
}

func stopService(name string) error {
	cmd := exec.Command("sc", "stop", name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// sc stop may return non-zero if already stopped
		printer.PrintWarning("停止服务 %s: %s", name, string(output))
		return nil
	}
	printer.PrintSuccess("服务 %s 已停止", name)
	return nil
}
