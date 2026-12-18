package fc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

type Client struct {
	http       *http.Client
	socketPath string
}

func NewClient(socketPath string) *Client {
	transport := &http.Transport{
		DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
			return net.Dial("unix", socketPath)
		},
	}
	return &Client{
		http:       &http.Client{Transport: transport, Timeout: 10 * time.Second},
		socketPath: socketPath,
	}
}

func (c *Client) put(path string, body any) error {
	return c.do(http.MethodPut, path, body)
}

func (c *Client) patch(path string, body any) error {
	return c.do(http.MethodPatch, path, body)
}

func (c *Client) do(method, path string, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(method, "http://localhost"+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		var buf bytes.Buffer
		buf.ReadFrom(resp.Body)
		return fmt.Errorf("firecracker API %s %s: %d %s", method, path, resp.StatusCode, buf.String())
	}
	return nil
}

func (c *Client) PutBootSource(bs BootSource) error {
	return c.put("/boot-source", bs)
}

func (c *Client) PutDrive(d Drive) error {
	return c.put("/drives/"+d.DriveID, d)
}

func (c *Client) PutNetworkInterface(iface NetworkInterface) error {
	return c.put("/network-interfaces/"+iface.IfaceID, iface)
}

func (c *Client) PutMachineConfig(cfg MachineConfig) error {
	return c.put("/machine-config", cfg)
}

func (c *Client) StartInstance() error {
	return c.put("/actions", Action{ActionType: "InstanceStart"})
}

func (c *Client) PauseVM() error {
	return c.patch("/vm", VMStatePatch{State: "Paused"})
}

func (c *Client) ResumeVM() error {
	return c.patch("/vm", VMStatePatch{State: "Resumed"})
}

func (c *Client) CreateSnapshot(snapPath, memPath string) error {
	return c.put("/snapshot/create", SnapshotCreateRequest{
		SnapshotPath: snapPath,
		MemFilePath:  memPath,
		SnapshotType: "Full",
	})
}

func (c *Client) LoadSnapshot(snapPath, memPath string) error {
	return c.put("/snapshot/load", SnapshotLoadRequest{
		SnapshotPath:        snapPath,
		MemFilePath:         memPath,
		EnableDiffSnapshots: false,
		ResumeVM:            true,
	})
}

// WaitReady polls the socket until the Firecracker API responds or timeout.
func (c *Client) WaitReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.Dial("unix", c.socketPath)
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("firecracker socket %s not ready after %s", c.socketPath, timeout)
}
