package main

import (
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

func main() {
	cobra.EnableCommandSorting = false
	if err := Execute(); err != nil {
		os.Exit(1)
	}
}
