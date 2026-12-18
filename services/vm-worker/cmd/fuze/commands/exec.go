package commands

import (
	"fmt"
	"strings"

	"github.com/Naveenravi07/fuze/services/vm-worker/internal/vm"
	"github.com/spf13/cobra"
)

var execCmd = &cobra.Command{
	Use:   "exec <vm-id-or-name> -- <command>",
	Short: "Execute a command inside a running microVM via SSH",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		state, err := vm.Load(args[0])
		if err != nil {
			return err
		}

		// Everything after -- is the command.
		argsLenAtDash := cmd.ArgsLenAtDash()
		if argsLenAtDash < 0 {
			return fmt.Errorf("use: fuze exec <vm> -- <command>")
		}
		command := strings.Join(args[argsLenAtDash:], " ")
		return vm.Exec(state, command)
	},
}
