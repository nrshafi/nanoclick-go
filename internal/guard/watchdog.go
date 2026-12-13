package guard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"github.com/nrshafi/nanoclick-go/internal/platform"
)

// WatchdogFlag is the CLI subcommand flag that starts the out-of-process input rescue watchdog.
const WatchdogFlag = "--watchdog"

// RunWatchdog monitors parentPID until that process terminates, then immediately
// calls backend.ReleaseAllButtons() so no injected mouse buttons remain stuck down.
func RunWatchdog(parentPID int, backend platform.Backend) error {
	if parentPID <= 0 {
		return fmt.Errorf("invalid parent PID: %d", parentPID)
	}
	if backend == nil {
		return errors.New("backend cannot be nil")
	}
	waitForParentExit(parentPID)
	return backend.ReleaseAllButtons()
}

// SpawnWatchdog launches a detached child instance of the current executable running
// `<exe> --watchdog <parentPID>` so stuck buttons are rescued if the parent crashes.
func SpawnWatchdog(parentPID int) (*os.Process, error) {
	if parentPID <= 0 {
		return nil, fmt.Errorf("invalid parent PID: %d", parentPID)
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("resolve executable path: %w", err)
	}
	cmd := exec.Command(exe, WatchdogFlag, strconv.Itoa(parentPID))
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	configureWatchdogCmd(cmd)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("spawn watchdog process: %w", err)
	}
	return cmd.Process, nil
}
