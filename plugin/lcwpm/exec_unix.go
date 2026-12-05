//go:build (linux && !android) || (darwin && !ios)

package plugin_lcwpm

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func launchSupported() error { return nil }

func replaceProcess(path string, plan launchPlan) error {
	if err := markExtraDescriptors(); err != nil {
		return fmt.Errorf("prepare Codex file descriptors: %w", err)
	}
	// The TUI has stopped watching terminal signals and restored the terminal.
	// Exec replaces the process image, including all launcher threads.
	return fmt.Errorf("exec native Codex %q: %w", path, unix.Exec(path, plan.args, plan.env))
}
