package commands

import (
	"fmt"

	"github.com/Naveenravi07/fuze/services/vm-worker/internal/vm"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all microVMs",
	RunE: func(cmd *cobra.Command, args []string) error {
		states, err := vm.ListAll()
		if err != nil {
			return err
		}
		if len(states) == 0 {
			fmt.Println("No VMs found.")
			return nil
		}
		fmt.Printf("%-36s  %-16s  %-10s  %-16s  %s\n", "ID", "NAME", "STATUS", "GUEST IP", "CREATED")
		fmt.Printf("%-36s  %-16s  %-10s  %-16s  %s\n",
			"------------------------------------", "----------------", "----------", "----------------", "-------")
		for _, s := range states {
			fmt.Printf("%-36s  %-16s  %-10s  %-16s  %s\n",
				s.ID, s.Name, s.Status, s.GuestIP, s.CreatedAt.Format("2006-01-02 15:04"))
		}
		return nil
	},
}
