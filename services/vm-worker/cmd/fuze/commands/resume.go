package commands

import (
	"fmt"

	"github.com/Naveenravi07/fuze/services/vm-worker/internal/vm"
	"github.com/spf13/cobra"
)

var resumeCmd = &cobra.Command{
	Use:   "resume <vm-id-or-name>",
	Short: "Resume a paused microVM from its snapshot",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		state, err := vm.Load(args[0])
		if err != nil {
			return err
		}
		fmt.Printf("Resuming VM %q from snapshot...\n", state.Name)
		if err := vm.Resume(state); err != nil {
			return err
		}
		fmt.Printf("VM %q is running. Guest IP: %s\n", state.Name, state.GuestIP)
		return nil
	},
}
