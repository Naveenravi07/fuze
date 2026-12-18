package main

import (
	"os"

	"github.com/Naveenravi07/fuze/services/vm-worker/cmd/fuze/commands"
)

func main() {
	if err := commands.Root.Execute(); err != nil {
		os.Exit(1)
	}
}
