package printer

import (
	"fmt"

	"github.com/fatih/color"
)

var (
	Success = color.New(color.FgGreen).SprintFunc()
	Error   = color.New(color.FgRed).SprintFunc()
	Info    = color.New(color.FgBlue).SprintFunc()
	Warning = color.New(color.FgYellow).SprintFunc()
	Bold    = color.New(color.Bold).SprintFunc()
)

func PrintSuccess(format string, a ...interface{}) {
	fmt.Println(Success(fmt.Sprintf(format, a...)))
}

func PrintError(format string, a ...interface{}) {
	fmt.Fprintln(color.Error, Error(fmt.Sprintf(format, a...)))
}

func PrintInfo(format string, a ...interface{}) {
	fmt.Println(Info(fmt.Sprintf(format, a...)))
}

func PrintWarning(format string, a ...interface{}) {
	fmt.Println(Warning(fmt.Sprintf(format, a...)))
}

func PrintBold(format string, a ...interface{}) {
	fmt.Println(Bold(fmt.Sprintf(format, a...)))
}
