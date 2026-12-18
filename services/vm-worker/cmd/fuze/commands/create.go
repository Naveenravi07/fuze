package commands

import (
	"fmt"

	"github.com/Naveenravi07/fuze/services/vm-worker/internal/vm"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create and boot a new microVM",
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		name, _ := f.GetString("name")
		kernel, _ := f.GetString("kernel")
		rootfs, _ := f.GetString("rootfs")
		sshKey, _ := f.GetString("ssh-key")
		sshUser, _ := f.GetString("ssh-user")
		vcpus, _ := f.GetInt64("vcpu")
		mem, _ := f.GetInt64("mem")

		fmt.Printf("Creating VM %q...\n", name)
		state, err := vm.Create(vm.CreateConfig{
			Name:    name,
			Kernel:  kernel,
			Rootfs:  rootfs,
			SSHKey:  sshKey,
			SSHUser: sshUser,
			VCPUs:   vcpus,
			MemMiB:  mem,
		})
		if err != nil {
			return err
		}

		fmt.Printf("VM created successfully\n")
		fmt.Printf("  ID:       %s\n", state.ID)
		fmt.Printf("  Name:     %s\n", state.Name)
		fmt.Printf("  Guest IP: %s\n", state.GuestIP)
		fmt.Printf("  PID:      %d\n", state.PID)
		return nil
	},
}

func init() {
	f := createCmd.Flags()
	f.String("name", "", "VM name (required)")
	f.String("kernel", "", "Path to uncompressed kernel image (required)")
	f.String("rootfs", "", "Path to rootfs ext4 image (required)")
	f.String("ssh-key", "", "Path to SSH private key for exec (required)")
	f.String("ssh-user", "root", "SSH username")
	f.Int64("vcpu", 2, "Number of vCPUs")
	f.Int64("mem", 512, "Memory in MiB")

	_ = createCmd.MarkFlagRequired("name")
	_ = createCmd.MarkFlagRequired("kernel")
	_ = createCmd.MarkFlagRequired("rootfs")
}
