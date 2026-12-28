// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package browserlogin

import (
	"errors"
	"testing"
)

// A stopped display must be restartable, and a failed start must not latch
// forever: both were broken by the sync.Once that never reset.
func TestAcquireVirtualDisplayRestartsAfterStopAndError(t *testing.T) {
	calls := 0
	fail := false
	oldStarter, oldCur := virtualDisplayStarter, virtualDisplayCur
	t.Cleanup(func() {
		virtualDisplayStarter, virtualDisplayCur = oldStarter, oldCur
	})
	virtualDisplayStarter = func() (*virtualDisplay, error) {
		calls++
		if fail {
			return nil, errors.New("xvfb start timeout")
		}
		return &virtualDisplay{display: ":99"}, nil
	}

	virtualDisplayMu.Lock()
	virtualDisplayCur = nil
	first, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || first.display != ":99" {
		t.Fatalf("first acquire = %v, %v", first, err)
	}

	stopVirtualDisplay()

	virtualDisplayMu.Lock()
	second, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || second.display != ":99" || calls != 2 {
		t.Fatalf("after stop: acquire = %v, %v, calls = %d; want a fresh start", second, err, calls)
	}

	stopVirtualDisplay()
	fail = true
	virtualDisplayMu.Lock()
	_, err = acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err == nil {
		t.Fatal("a failing starter must return its error")
	}
	fail = false
	virtualDisplayMu.Lock()
	third, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || third.display != ":99" || calls != 4 {
		t.Fatalf("after failure: acquire = %v, %v, calls = %d; want a retry", third, err, calls)
	}
	stopVirtualDisplay()
}
