//go:build (linux && !android) || (darwin && !ios)

package plugin_lcwpm

import (
	"errors"
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

func markDescriptorsIn(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		fd, err := strconv.Atoi(entry.Name())
		if err == nil && fd >= 3 {
			if err := markDescriptor(fd); err != nil {
				return err
			}
		}
	}
	return nil
}

func markDescriptor(fd int) error {
	_, err := unix.FcntlInt(uintptr(fd), unix.F_SETFD, unix.FD_CLOEXEC)
	if errors.Is(err, unix.EBADF) {
		return nil
	}
	return err
}
