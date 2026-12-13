//go:build windows

package guard

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

const (
	createNoWindow         = 0x08000000
	createBreakawayFromJob = 0x01000000
)

func waitForParentExit(parentPID int) {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(parentPID))
	if err != nil {
		// Parent already exited or cannot be opened; proceed immediately to rescue.
		return
	}
	defer windows.CloseHandle(h)
	_, _ = windows.WaitForSingleObject(h, windows.INFINITE)
}

func configureWatchdogCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow | createBreakawayFromJob,
	}
}
