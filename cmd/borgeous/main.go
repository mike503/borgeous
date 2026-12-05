// Command borgeous is an opinionated Borg backup wrapper.
package main

import (
	"os"

	"github.com/mike503/borgeous/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
