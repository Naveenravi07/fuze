package vm

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"time"
)

type Status string

const (
	StatusRunning Status = "running"
	StatusPaused  Status = "paused"
	StatusStopped Status = "stopped"
)

type State struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	PID        int       `json:"pid"`
	SocketPath string    `json:"socket_path"`
	TAPDevice  string    `json:"tap_device"`
	GuestIP    string    `json:"guest_ip"`
	HostIP     string    `json:"host_ip"`
	GuestMAC   string    `json:"guest_mac"`
	SSHKey     string    `json:"ssh_key"`
	SSHUser    string    `json:"ssh_user"`
	Kernel     string    `json:"kernel"`
	Rootfs     string    `json:"rootfs"`
	Status     Status    `json:"status"`
	Index      int       `json:"index"`
	CreatedAt  time.Time `json:"created_at"`
}

func fuzeDir() (string, error) {
	// When invoked via sudo, use the invoking user's home so state is
	// visible to both `sudo fuze create` and plain `fuze list`.
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
		u, err := user.Lookup(sudoUser)
		if err == nil {
			return filepath.Join(u.HomeDir, ".fuze"), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".fuze"), nil
}

func vmsDir() (string, error) {
	base, err := fuzeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "vms"), nil
}

func SnapshotDir(id string) (string, error) {
	base, err := fuzeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "snapshots", id), nil
}

func Save(s *State) error {
	dir, err := vmsDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, s.ID+".json"), data, 0644)
}

func Load(idOrName string) (*State, error) {
	all, err := ListAll()
	if err != nil {
		return nil, err
	}
	for _, s := range all {
		if s.ID == idOrName || s.Name == idOrName {
			return s, nil
		}
	}
	return nil, fmt.Errorf("VM %q not found", idOrName)
}

func ListAll() ([]*State, error) {
	dir, err := vmsDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var states []*State
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var s State
		if err := json.Unmarshal(data, &s); err != nil {
			continue
		}
		states = append(states, &s)
	}
	return states, nil
}

func Delete(id string) error {
	dir, err := vmsDir()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(dir, id+".json"))
}

// NextIndex returns the lowest non-conflicting slot index.
func NextIndex() (int, error) {
	all, err := ListAll()
	if err != nil {
		return 0, err
	}
	used := make(map[int]bool)
	for _, s := range all {
		used[s.Index] = true
	}
	for i := 0; ; i++ {
		if !used[i] {
			return i, nil
		}
	}
}
