//go:build windows

package edge

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

// A failed MoveFocus used to end the process through errorCallback. That
// cannot be asserted in-process, so the call runs in a child test process.
func TestFocusErrorDoesNotExit(t *testing.T) {
	if os.Getenv("WEBVIEW2_FOCUS_CHILD") == "1" {
		const eInvalidArg = 0x80070057
		e := NewChromium()
		e.controller = &ICoreWebView2Controller{vtbl: &_ICoreWebView2ControllerVtbl{
			MoveFocus: NewComProc(func(this, reason uintptr) uintptr { return eInvalidArg }),
		}}
		e.Focus()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestFocusErrorDoesNotExit$")
	cmd.Env = append(os.Environ(), "WEBVIEW2_FOCUS_CHILD=1")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "a failed focus request ended the process:\n%s", out)
}

func TestFocusBeforeControllerIsReady(t *testing.T) {
	NewChromium().Focus()
}
