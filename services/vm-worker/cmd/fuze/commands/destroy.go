package commands

import (
	"fmt"

	"github.com/Naveenravi07/fuze/services/vm-worker/internal/vm"
	"github.com/spf13/cobra"
)

var destroyCmd = &cobra.Command{
	Use:   "destroy <vm-id-or-name>",
	Short: "Destroy a microVM and clean up all resources",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		state, err := vm.Load(args[0])
		if err != nil {
			return err
		}
		fmt.Printf("Destroying VM %q (PID %d)...\n", state.Name, state.PID)
		if err := vm.Destroy(state); err != nil {
			return err
		}
		fmt.Printf("VM %q destroyed.\n", state.Name)
		return nil
	},
}
