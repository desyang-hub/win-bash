package file

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/spf13/cobra"

	"github.com/win-bash/pkg/printer"
)

var (
	rmForce     bool
	rmRecursive bool
	rmVerbose   bool
	rmPermanent bool
)

var rmCmd = &cobra.Command{
	Use:   "rm [paths...]",
	Short: "删除文件或目录",
	Long:  `删除文件或目录，类似 Linux rm。默认移入 Windows 回收站（可恢复），-f 强制不提示，-r 递归删除目录，-p 永久删除。`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		deleted := 0
		for _, path := range args {
			if err := rm(path); err != nil {
				printer.PrintError("删除失败 %s: %v", path, err)
			} else {
				deleted++
			}
		}
		printer.PrintBold("完成: %d 个文件/目录已删除", deleted)
		return nil
	},
}

func init() {
	rmCmd.Flags().BoolVarP(&rmForce, "force", "f", false, "不提示确认")
	rmCmd.Flags().BoolVarP(&rmRecursive, "recursive", "r", false, "递归删除目录及其内容")
	rmCmd.Flags().BoolVarP(&rmVerbose, "verbose", "v", false, "详细显示删除过程")
	rmCmd.Flags().BoolVarP(&rmPermanent, "permanent", "p", false, "永久删除（不走回收站）")
}

func rm(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if rmForce {
			if rmVerbose {
				fmt.Fprintf(os.Stderr, "rm: %s: 文件不存在，忽略\n", path)
			}
			return nil
		}
		return fmt.Errorf("文件不存在: %s", path)
	}

	// 提示确认
	if !rmForce {
		perma := ""
		if rmPermanent {
			perma = "（永久删除，不可恢复）"
		}
		if !confirm(fmt.Sprintf("rm: 确认删除 %s %s? [y/N] ", path, perma)) {
			return fmt.Errorf("用户取消")
		}
	}

	if info.IsDir() {
		if !rmRecursive && !rmPermanent {
			return moveToRecycleBin(path)
		}
		if rmPermanent {
			return rmDirPermanently(path)
		}
		return rmDirToRecycleBin(path)
	}

	// 单个文件
	if rmPermanent {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("永久删除失败: %w", err)
		}
		if rmVerbose {
			fmt.Fprintf(os.Stderr, "rm: 已永久删除 %s\n", path)
		} else {
			printer.PrintSuccess("已永久删除 %s", path)
		}
		return nil
	}
	return moveToRecycleBin(path)
}

// moveToRecycleBin 使用 Windows Shell API (SHFileOperationW) 将文件/目录移入回收站。
func moveToRecycleBin(path string) error {
	dll := syscall.NewLazyDLL("shell32.dll")
	proc := dll.NewProc("SHFileOperationW")

	pFrom, err := makeDoubleNullStr(path)
	if err != nil {
		return fmt.Errorf("路径编码失败: %w", err)
	}

	// 使用原生 struct 确保正确的内存对齐和布局。
	// SHFILEOPSTRUCTW 的前几个字段就足够完成删除操作。
	var op shOp
	op.wFunc = FO_DELETE
	op.pFrom = uintptr(unsafe.Pointer(&pFrom[0]))
	op.fFlags = uint16(FOF_ALLOWUNDO | FOF_NOERRORSDIALOG)
	if rmForce {
		op.fFlags |= FOF_NOCONFIRMATION
	}

	ret, _, lastErr := proc.Call(uintptr(unsafe.Pointer(&op)))

	if ret != 0 {
		errStr := ""
		if lastErr != nil {
			errStr = lastErr.Error()
		}
		return fmt.Errorf("SHFileOperation 失败 (错误码 %d, %s)", ret, errStr)
	}

	if rmVerbose {
		fmt.Fprintf(os.Stderr, "rm: 已移入回收站 %s\n", path)
	} else {
		printer.PrintSuccess("已移入回收站 %s", path)
	}
	return nil
}

// rmDirToRecycleBin 递归将目录下所有内容逐个移入回收站。
// 逐个子项使用回收站方式删除，最后删除空目录本身。
func rmDirToRecycleBin(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.Name() == "." || entry.Name() == ".." {
			continue
		}
		entryPath := filepath.Join(dir, entry.Name())
		if err := rm(entryPath); err != nil {
			if rmForce {
				continue
			}
			return err
		}
	}

	return moveToRecycleBin(dir)
}

// rmDirPermanently 永久递归删除目录。
func rmDirPermanently(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		entryPath := filepath.Join(dir, entry.Name())
		info, _ := os.Stat(entryPath)
		if info.IsDir() {
			if err := rmDirPermanently(entryPath); err != nil {
				if rmForce {
					continue
				}
				return err
			}
		} else {
			if err := os.Remove(entryPath); err != nil {
				if rmForce {
					continue
				}
				return err
			}
		}
	}
	return os.Remove(dir)
}

// makeDoubleNullStr 构造双 null 终止的 UTF-16 字符串（Windows API 格式）。
func makeDoubleNullStr(s string) ([]uint16, error) {
	r, err := syscall.UTF16FromString(s)
	if err != nil {
		return nil, err
	}
	return append(r, 0), nil
}

func confirm(prompt string) bool {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		resp := strings.TrimSpace(strings.ToLower(scanner.Text()))
		return resp == "y" || resp == "yes"
	}
	return false
}

// Windows Shell API constants
const (
	FO_DELETE          = 0x0003
	FOF_ALLOWUNDO      = 0x0040
	FOF_NOCONFIRMATION = 0x0010
	FOF_NOERRORSDIALOG = 0x1000
)

// shOp 是 SHFILEOPSTRUCTW 的子集，只包含删除操作所需字段。
// 使用原生 struct 确保正确的内存对齐。
// 完整结构见: https://learn.microsoft.com/en-us/windows/win32/api/shellapi/ns-shellapi-shfileoperationw
type shOp struct {
	hwnd      uintptr
	wFunc     uint32
	pFrom     uintptr
	pTo       uintptr
	fFlags    uint16
	fAborted  byte
	padding   [3]byte
	fileName  uintptr
	fAborted2 byte
	padding2  [7]byte
}
