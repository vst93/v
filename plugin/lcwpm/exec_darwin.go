//go:build darwin && !ios

package plugin_lcwpm

import "golang.org/x/sys/unix"

func markExtraDescriptors() error {
	// macOS /dev/fd need not enumerate all open descriptors.
	var limit unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_NOFILE, &limit); err != nil {
		return err
	}
	maxOpen, err := unix.SysctlUint32("kern.maxfilesperproc")
	if err != nil {
		return err
	}
	upper := uint64(maxOpen)
	if limit.Cur != unix.RLIM_INFINITY {
		upper = max(upper, limit.Cur)
	}
	for fd := 3; fd < int(upper); fd++ {
		if err := markDescriptor(fd); err != nil {
			return err
		}
	}
	return nil
}
