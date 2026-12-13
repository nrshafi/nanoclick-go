//go:build !windows

package guard

import (
	"os/exec"
	"syscall"
	"time"
)

const unixWatchdogPollInterval = 50 * time.Millisecond

func waitForParentExit(parentPID int) {
	for {
		err := syscall.Kill(parentPID, 0)
		if err != nil && err != syscall.EPERM {
			// Process no longer exists (ESRCH).
			return
		}
		time.Sleep(unixWatchdogPollInterval)
	}
}

func configureWatchdogCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
}
