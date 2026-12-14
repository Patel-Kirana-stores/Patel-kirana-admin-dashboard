package voice

import (
	"os/exec"
	"syscall"
)

// hide keeps the engine's console window from flashing up over the app.
func hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
