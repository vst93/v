package plugin_shutdown

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type commandSpec struct {
	Path string
	Args []string
}

func (c commandSpec) String() string {
	if len(c.Args) == 0 {
		return c.Path
	}
	return c.Path + " " + strings.Join(c.Args, " ")
}

type binaryLookup func(names []string, fallbacks []string) (string, error)

func defaultLookup(names []string, fallbacks []string) (string, error) {
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	for _, path := range fallbacks {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", fmt.Errorf("none of %s found", strings.Join(names, ", "))
}

func argsFor(reboot bool, shutdownArgs, rebootArgs []string) []string {
	if reboot {
		return rebootArgs
	}
	return shutdownArgs
}

// resolveCommand probes the current platform for a usable shutdown command.
// It never executes the command; failures are reported before any countdown.
func resolveCommand(goos string, reboot bool, lookup binaryLookup) (commandSpec, error) {
	switch goos {
	case "windows":
		path, err := lookup([]string{"shutdown.exe", "shutdown"}, nil)
		if err != nil {
			return commandSpec{}, fmt.Errorf("timed shutdown is not supported on windows: shutdown.exe was not found in PATH")
		}
		return commandSpec{Path: path, Args: argsFor(reboot, []string{"/s", "/t", "0"}, []string{"/r", "/t", "0"})}, nil

	case "darwin":
		path, err := lookup([]string{"shutdown"}, []string{"/sbin/shutdown", "/usr/sbin/shutdown", "/usr/bin/shutdown"})
		if err != nil {
			return commandSpec{}, fmt.Errorf("timed shutdown is not supported on macOS: no shutdown command was found in PATH or /sbin")
		}
		return commandSpec{Path: path, Args: argsFor(reboot, []string{"-h", "now"}, []string{"-r", "now"})}, nil

	case "linux":
		if path, err := lookup([]string{"shutdown"}, []string{"/sbin/shutdown", "/usr/sbin/shutdown", "/usr/bin/shutdown"}); err == nil {
			return commandSpec{Path: path, Args: argsFor(reboot, []string{"-h", "now"}, []string{"-r", "now"})}, nil
		}
		if path, err := lookup([]string{"systemctl"}, []string{"/bin/systemctl", "/usr/bin/systemctl"}); err == nil {
			return commandSpec{Path: path, Args: argsFor(reboot, []string{"poweroff"}, []string{"reboot"})}, nil
		}
		name := "poweroff"
		if reboot {
			name = "reboot"
		}
		fallbacks := []string{"/sbin/" + name, "/usr/sbin/" + name, "/usr/bin/" + name}
		if path, err := lookup([]string{name}, fallbacks); err == nil {
			return commandSpec{Path: path}, nil
		}
		return commandSpec{}, fmt.Errorf("timed shutdown is not supported on linux: none of shutdown, systemctl, or %s was found in PATH or standard locations", name)

	case "android":
		path, err := lookup([]string{"svc"}, []string{"/system/bin/svc", "/system/xbin/svc"})
		if err != nil {
			return commandSpec{}, fmt.Errorf("timed shutdown is not supported on Android: svc was not found; Android/Termux usually requires root to power off the device")
		}
		return commandSpec{Path: path, Args: argsFor(reboot, []string{"power", "shutdown"}, []string{"power", "reboot"})}, nil

	case "freebsd", "openbsd", "netbsd", "dragonfly":
		path, err := lookup([]string{"shutdown"}, []string{"/sbin/shutdown", "/usr/sbin/shutdown"})
		if err != nil {
			return commandSpec{}, fmt.Errorf("timed shutdown is not supported on %s: no shutdown command was found", goos)
		}
		return commandSpec{Path: path, Args: argsFor(reboot, []string{"-p", "now"}, []string{"-r", "now"})}, nil

	default:
		return commandSpec{}, fmt.Errorf("timed shutdown is not supported on %s: no supported system shutdown command was found", goos)
	}
}
