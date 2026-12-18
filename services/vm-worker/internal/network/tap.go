package network

import (
	"fmt"
	"os/exec"
)

// Config holds the network parameters derived from a VM's index slot.
type Config struct {
	TAPDevice string
	HostIP    string // IP assigned to the TAP (host side)
	GuestIP   string // IP configured inside the guest via kernel boot args
	GuestMAC  string
}

// AllocForIndex returns the network config for slot n (0-indexed).
// Each slot gets its own /24: 172.16.n.0/24.
func AllocForIndex(n int) Config {
	return Config{
		TAPDevice: fmt.Sprintf("fuzetap%d", n),
		HostIP:    fmt.Sprintf("172.16.%d.1", n),
		GuestIP:   fmt.Sprintf("172.16.%d.2", n),
		GuestMAC:  fmt.Sprintf("AA:FC:00:00:00:%02x", n),
	}
}

// BootArgs returns the kernel ip= string for static guest networking.
func (c Config) BootArgs() string {
	return fmt.Sprintf("ip=%s::%s:255.255.255.0::eth0:off", c.GuestIP, c.HostIP)
}

func tapExists(device string) bool {
	out, err := exec.Command("ip", "link", "show", device).CombinedOutput()
	return err == nil && len(out) > 0
}

func CreateTAP(cfg Config) error {
	// If a stale TAP from a crashed VM exists, tear it down before recreating.
	if tapExists(cfg.TAPDevice) {
		_ = DeleteTAP(cfg.TAPDevice)
	}

	cmds := [][]string{
		{"ip", "tuntap", "add", cfg.TAPDevice, "mode", "tap"},
		{"ip", "addr", "add", cfg.HostIP + "/24", "dev", cfg.TAPDevice},
		{"ip", "link", "set", cfg.TAPDevice, "up"},
	}
	for _, args := range cmds {
		if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
			return fmt.Errorf("network setup %v: %w — %s", args, err, out)
		}
	}
	return nil
}

func DeleteTAP(device string) error {
	out, err := exec.Command("ip", "link", "delete", device).CombinedOutput()
	if err != nil {
		return fmt.Errorf("delete TAP %s: %w — %s", device, err, out)
	}
	return nil
}
