//go:build linux && !android

package plugin_lcwpm

import (
	"errors"

	"golang.org/x/sys/unix"
)

func markExtraDescriptors() error {
	err := unix.CloseRange(3, 0xffffffff, unix.CLOSE_RANGE_CLOEXEC)
	if err == nil {
		return nil
	}
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.EPERM) {
		return markDescriptorsIn("/proc/self/fd")
	}
	return err
}
