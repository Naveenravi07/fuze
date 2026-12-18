package commands

import "github.com/spf13/cobra"

var Root = &cobra.Command{
	Use:   "fuze",
	Short: "Fuze — Firecracker microVM manager",
}

func init() {
	Root.AddCommand(createCmd, listCmd, execCmd, pauseCmd, resumeCmd, destroyCmd)
}
