package main

import (
	"os"

	"github.com/du0wen/kiosk/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
