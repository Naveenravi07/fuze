package vm

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Naveenravi07/fuze/services/vm-worker/internal/fc"
	"github.com/Naveenravi07/fuze/services/vm-worker/internal/network"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

const firecrackerBin = "/usr/local/bin/firecracker"

func isConnRefused(err error) bool {
	return err != nil && strings.Contains(err.Error(), "connection refused")
}

type CreateConfig struct {
	Name    string
	Kernel  string
	Rootfs  string
	SSHKey  string
	SSHUser string
	VCPUs   int64
	MemMiB  int64
}

func Create(cfg CreateConfig) (*State, error) {
	all, err := ListAll()
	if err != nil {
		return nil, err
	}
	for _, s := range all {
		if s.Name == cfg.Name {
			return nil, fmt.Errorf("VM named %q already exists (id: %s, status: %s)", cfg.Name, s.ID, s.Status)
		}
	}

	index, err := NextIndex()
	if err != nil {
		return nil, err
	}

	id := uuid.New().String()
	socketPath := fmt.Sprintf("/tmp/fuze-%s.sock", id)
	net := network.AllocForIndex(index)

	bootArgs := fmt.Sprintf(
		"console=ttyS0 reboot=k panic=1 pci=off %s",
		net.BootArgs(),
	)

	if err := network.CreateTAP(net); err != nil {
		return nil, fmt.Errorf("create TAP: %w", err)
	}

	proc := exec.Command(firecrackerBin, "--api-sock", socketPath)
	proc.Stdout = nil
	proc.Stderr = nil
	proc.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := proc.Start(); err != nil {
		_ = network.DeleteTAP(net.TAPDevice)
		return nil, fmt.Errorf("start firecracker: %w", err)
	}

	client := fc.NewClient(socketPath)
	if err := client.WaitReady(5 * time.Second); err != nil {
		_ = proc.Process.Kill()
		_ = network.DeleteTAP(net.TAPDevice)
		return nil, err
	}

	steps := []func() error{
		func() error {
			return client.PutMachineConfig(fc.MachineConfig{
				VCPUCount:  cfg.VCPUs,
				MemSizeMiB: cfg.MemMiB,
			})
		},
		func() error {
			return client.PutBootSource(fc.BootSource{
				KernelImagePath: cfg.Kernel,
				BootArgs:        bootArgs,
			})
		},
		func() error {
			return client.PutDrive(fc.Drive{
				DriveID:      "rootfs",
				PathOnHost:   cfg.Rootfs,
				IsRootDevice: true,
				IsReadOnly:   false,
			})
		},
		func() error {
			return client.PutNetworkInterface(fc.NetworkInterface{
				IfaceID:     "eth0",
				GuestMAC:    net.GuestMAC,
				HostDevName: net.TAPDevice,
			})
		},
		func() error { return client.StartInstance() },
	}

	for _, step := range steps {
		if err := step(); err != nil {
			_ = proc.Process.Kill()
			_ = network.DeleteTAP(net.TAPDevice)
			return nil, err
		}
	}

	state := &State{
		ID:         id,
		Name:       cfg.Name,
		PID:        proc.Process.Pid,
		SocketPath: socketPath,
		TAPDevice:  net.TAPDevice,
		GuestIP:    net.GuestIP,
		HostIP:     net.HostIP,
		GuestMAC:   net.GuestMAC,
		SSHKey:     cfg.SSHKey,
		SSHUser:    cfg.SSHUser,
		Kernel:     cfg.Kernel,
		Rootfs:     cfg.Rootfs,
		Status:     StatusRunning,
		Index:      index,
		CreatedAt:  time.Now(),
	}
	return state, Save(state)
}

func Pause(s *State) error {
	if s.Status != StatusRunning {
		return fmt.Errorf("VM %s is not running (status: %s)", s.Name, s.Status)
	}

	client := fc.NewClient(s.SocketPath)
	if err := client.PauseVM(); err != nil {
		return fmt.Errorf("pause vCPUs: %w", err)
	}

	snapDir, err := SnapshotDir(s.ID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(snapDir, 0755); err != nil {
		return err
	}

	snapPath := filepath.Join(snapDir, "snapshot.snap")
	memPath := filepath.Join(snapDir, "snapshot.mem")

	if err := client.CreateSnapshot(snapPath, memPath); err != nil {
		return fmt.Errorf("create snapshot: %w", err)
	}

	proc, err := os.FindProcess(s.PID)
	if err == nil {
		_ = proc.Kill()
	}
	_ = os.Remove(s.SocketPath)
	_ = network.DeleteTAP(s.TAPDevice)

	s.Status = StatusPaused
	s.PID = 0
	s.SocketPath = ""
	return Save(s)
}

func Resume(s *State) error {
	if s.Status != StatusPaused {
		return fmt.Errorf("VM %s is not paused (status: %s)", s.Name, s.Status)
	}

	snapDir, err := SnapshotDir(s.ID)
	if err != nil {
		return err
	}
	snapPath := filepath.Join(snapDir, "snapshot.snap")
	memPath := filepath.Join(snapDir, "snapshot.mem")

	net := network.AllocForIndex(s.Index)
	if err := network.CreateTAP(net); err != nil {
		return fmt.Errorf("recreate TAP: %w", err)
	}

	socketPath := fmt.Sprintf("/tmp/fuze-%s.sock", s.ID)
	proc := exec.Command(firecrackerBin, "--api-sock", socketPath)
	proc.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := proc.Start(); err != nil {
		_ = network.DeleteTAP(net.TAPDevice)
		return fmt.Errorf("start firecracker: %w", err)
	}

	client := fc.NewClient(socketPath)
	if err := client.WaitReady(5 * time.Second); err != nil {
		_ = proc.Process.Kill()
		_ = network.DeleteTAP(net.TAPDevice)
		return err
	}

	if err := client.LoadSnapshot(snapPath, memPath); err != nil {
		_ = proc.Process.Kill()
		_ = network.DeleteTAP(net.TAPDevice)
		return fmt.Errorf("load snapshot: %w", err)
	}

	s.PID = proc.Process.Pid
	s.SocketPath = socketPath
	s.Status = StatusRunning
	return Save(s)
}

func Destroy(s *State) error {
	if s.PID > 0 {
		if proc, err := os.FindProcess(s.PID); err == nil {
			_ = proc.Kill()
		}
	}
	if s.SocketPath != "" {
		_ = os.Remove(s.SocketPath)
	}
	if s.TAPDevice != "" {
		_ = network.DeleteTAP(s.TAPDevice)
	}

	snapDir, _ := SnapshotDir(s.ID)
	_ = os.RemoveAll(snapDir)

	return Delete(s.ID)
}

func Exec(s *State, command string) error {
	if s.Status != StatusRunning {
		return fmt.Errorf("VM %s is not running (status: %s)", s.Name, s.Status)
	}

	key, err := os.ReadFile(s.SSHKey)
	if err != nil {
		return fmt.Errorf("read SSH key %s: %w", s.SSHKey, err)
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return fmt.Errorf("parse SSH key: %w", err)
	}

	sshCfg := &ssh.ClientConfig{
		User:            s.SSHUser,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	var client *ssh.Client
	addr := net.JoinHostPort(s.GuestIP, "22")
	// Retry only while the SSH daemon is still starting up (connection refused).
	// Any other error (unreachable, auth failure) is permanent — fail immediately.
	for attempt := 0; attempt < 30; attempt++ {
		client, err = ssh.Dial("tcp", addr, sshCfg)
		if err == nil {
			break
		}
		if !isConnRefused(err) {
			break
		}
		time.Sleep(time.Second)
	}
	if err != nil {
		return fmt.Errorf("SSH connect to %s: %w", addr, err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	session.Stdout = os.Stdout
	session.Stderr = os.Stderr
	return session.Run(command)
}
