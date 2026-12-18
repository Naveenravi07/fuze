package commands

import (
	"fmt"

	"github.com/Naveenravi07/fuze/services/vm-worker/internal/vm"
	"github.com/spf13/cobra"
)

var pauseCmd = &cobra.Command{
	Use:   "pause <vm-id-or-name>",
	Short: "Snapshot and pause a running microVM (durable — survives restarts)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		state, err := vm.Load(args[0])
		if err != nil {
			return err
		}
		fmt.Printf("Pausing VM %q — snapshotting to disk...\n", state.Name)
		if err := vm.Pause(state); err != nil {
			return err
		}
		fmt.Printf("VM %q paused. Resume with: fuze resume %s\n", state.Name, state.Name)
		return nil
	},
}
