package main

import (
	"os"

	"github.com/green-slice/green-slice/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:]))
}
