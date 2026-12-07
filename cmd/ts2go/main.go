package main

import (
	"os"

	"github.com/DustinEwan/ts2go/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
