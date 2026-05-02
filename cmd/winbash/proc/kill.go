package proc

import (
	"fmt"
	"os/exec"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	killName  string
	killPID   int
	killForce bool
)

var killCmd = &cobra.Command{
	Use:   "kill (--name <name> | --pid <pid>)",
	Short: "终止进程",
	Long:  `终止指定名称或 PID 的进程。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if killName == "" && killPID == 0 {
			return fmt.Errorf("必须指定 --name 或 --pid")
		}
		if killName != "" && killPID != 0 {
			return fmt.Errorf("不能同时指定 --name 和 --pid")
		}

		if killName != "" {
			return killByName(killName)
		}
		return killByPID(killPID)
	},
}

func init() {
	killCmd.Flags().StringVarP(&killName, "name", "n", "", "进程名称（如 chrome.exe）")
	killCmd.Flags().IntVarP(&killPID, "pid", "p", 0, "进程 ID")
	killCmd.Flags().BoolVarP(&killForce, "force", "f", false, "强制终止")
}

func killByName(name string) error {
	processes, err := listProcesses()
	if err != nil {
		return err
	}

	found := false
	for _, p := range processes {
		if p.Name == name {
			if err := killPIDInt(p.PID); err != nil {
				printer.PrintError("终止进程 %s (PID %d) 失败: %v", name, p.PID, err)
			} else {
				printer.PrintSuccess("已终止进程 %s (PID %d)", name, p.PID)
				found = true
			}
		}
	}

	if !found {
		return fmt.Errorf("未找到名为 %s 的进程", name)
	}
	return nil
}

func killByPID(pid int) error {
	return killPIDInt(pid)
}

func killPIDInt(pid int) error {
	args := []string{"taskkill", "/F", "/PID", strconv.Itoa(pid)}
	if !killForce {
		args = []string{"taskkill", "/PID", strconv.Itoa(pid)}
	}
	cmd := exec.Command(args[0], args[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("taskkill 失败: %w, 输出: %s", err, string(output))
	}
	printer.PrintSuccess("已终止进程 (PID %d)", pid)
	return nil
}
