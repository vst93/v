//go:build !unix && !windows

package plugin_shutdown

import (
	"fmt"
	"os/exec"
)

func detachProcess(cmd *exec.Cmd) error {
	return fmt.Errorf("background mode is not supported on this operating system")
}

func terminateProcess(pid int) error {
	return fmt.Errorf("canceling a scheduled shutdown is not supported on this operating system")
}
