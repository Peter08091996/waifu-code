package main

import (
	"fmt"
	"os"

	"github.com/Peter08091996/waifu-code/internal/cli"
	"github.com/Peter08091996/waifu-code/internal/version"
)

func main() {
	// Set version from ldflags
	cli.SetVersion(version.Version, version.Commit, version.Date)

	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
