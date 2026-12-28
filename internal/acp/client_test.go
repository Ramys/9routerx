package acp

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const (
	helperFinalNotification = `{"jsonrpc":"2.0","method":"session/update","params":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"final"}}}`
	helperStderrMarker      = "acp-helper-stderr-marker"
)

// TestACPHelperProcess is not a real test: the client tests re-exec the test
// binary with ACP_HELPER_MODE set to get a subprocess with known behavior.
func TestACPHelperProcess(t *testing.T) {
	mode := os.Getenv("ACP_HELPER_MODE")
	if mode == "" {
		t.Skip("subprocess helper")
	}
	switch mode {
	case "final-output":
		// Emit one huge JSON line the reader must parse, then the last
		// JSON-RPC message and stderr line, then exit at once. The parse
		// keeps the reader busy while the process is already exiting.
		out := bufio.NewWriter(os.Stdout)
		_, _ = out.WriteString(`{"jsonrpc":"2.0","id":999999,"result":[`)
		for i := 0; i < 4<<20; i++ {
			if i > 0 {
				_ = out.WriteByte(',')
			}
			_ = out.WriteByte('0')
		}
		_, _ = out.WriteString("]}\n")
		_, _ = out.WriteString(helperFinalNotification + "\n")
		_ = out.Flush()
		errOut := bufio.NewWriter(os.Stderr)
		for i := 0; i < 500; i++ {
			_, _ = errOut.WriteString("stderr-noise\n")
		}
		_, _ = errOut.WriteString(helperStderrMarker + "\n")
		_ = errOut.Flush()
		os.Exit(0)
	case "block":
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	default:
		os.Exit(12)
	}
}

func helperCommand(t *testing.T, mode string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestACPHelperProcess$")
	cmd.Env = append(os.Environ(), "ACP_HELPER_MODE="+mode)
	return cmd
}

func stderrTail(c *Client) string {
	c.errMu.Lock()
	defer c.errMu.Unlock()
	return string(c.stderrTail)
}

// The helper writes its last JSON-RPC message and a stderr line, then exits at
// once. cmd.Wait must not close the pipes before both readers drained them,
// or that final message and stderr line are lost.
func TestClientKeepsFinalOutputBeforeDone(t *testing.T) {
	// The drop is a scheduling race, so one run proves little.
	for i := 0; i < 10; i++ {
		c, err := Start(helperCommand(t, "final-output"))
		if err != nil {
			t.Fatalf("iteration %d: Start: %v", i, err)
		}
		<-c.Done()
		select {
		case n := <-c.Notifications():
			if n.Method != "session/update" {
				c.Close()
				t.Fatalf("iteration %d: notification method = %q", i, n.Method)
			}
		default:
			c.Close()
			t.Fatalf("iteration %d: final notification lost before Done", i)
		}
		if tail := stderrTail(c); !strings.Contains(tail, helperStderrMarker) {
			c.Close()
			t.Fatalf("iteration %d: stderr tail = %q", i, tail)
		}
		c.Close()
	}
}

func TestClientCancelAndCloseShutDown(t *testing.T) {
	t.Run("context cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestACPHelperProcess$")
		cmd.Env = append(os.Environ(), "ACP_HELPER_MODE=block")
		c, err := Start(cmd)
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		cancel()
		select {
		case <-c.Done():
		case <-time.After(10 * time.Second):
			t.Fatal("Done not closed within 10s of context cancel")
		}
		c.Close()
	})
	t.Run("close", func(t *testing.T) {
		c, err := Start(helperCommand(t, "block"))
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		closed := make(chan struct{})
		go func() {
			c.Close()
			close(closed)
		}()
		select {
		case <-closed:
		case <-time.After(10 * time.Second):
			t.Fatal("Close did not return within 10s")
		}
	})
}
