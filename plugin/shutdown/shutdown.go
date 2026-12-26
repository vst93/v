package plugin_shutdown

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gookit/color"
	"golang.org/x/term"
)

const defaultGrace = 10 * time.Second

var errCanceled = errors.New("canceled")

// Shutdown schedules a system shutdown or restart after a countdown.
// Platform-specific command probing happens before any countdown starts.
type Shutdown struct {
	name        string
	version     string
	description string
	command     string
	args        map[string]string
	author      string
}

func (s *Shutdown) Init() error {
	s.name = "shutdown"
	s.version = "0.0.1"
	s.description = "schedule a system shutdown or restart with a cancelable countdown"
	s.command = "shutdown"
	s.args = map[string]string{
		"-seconds <n>":     "Delay before shutdown in seconds",
		"-hours <n>":       "Delay before shutdown in hours (decimals allowed)",
		"-grace <seconds>": "Final safety countdown before executing (default 10)",
		"-reboot":          "Restart instead of shutting down",
		"-background":      "Run the countdown in the background (alias: -bg)",
		"-cancel":          "Cancel a scheduled shutdown or restart",
		"-h":               "Show help",
	}
	s.author = "vst"
	return nil
}

func (s *Shutdown) GetName() string            { return s.name }
func (s *Shutdown) GetVersion() string         { return s.version }
func (s *Shutdown) GetDescription() string     { return s.description }
func (s *Shutdown) GetCommand() string         { return s.command }
func (s *Shutdown) GetArgs() map[string]string { return s.args }
func (s *Shutdown) GetAuthor() string          { return s.author }
func (s *Shutdown) GetAliases() []string       { return nil }
func (s *Shutdown) Stop() error                { return nil }

type options struct {
	delay      time.Duration
	grace      time.Duration
	reboot     bool
	background bool
	cancel     bool
	worker     bool
	help       bool
}

func (s *Shutdown) Run(args []string) error {
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	if opts.help {
		s.printHelp()
		return nil
	}
	if opts.cancel {
		return cancelScheduled()
	}

	spec, err := resolveCommand(runtime.GOOS, opts.reboot, defaultLookup)
	if err != nil {
		return err
	}

	if opts.background && !opts.worker {
		return startBackground(opts)
	}
	return runScheduled(opts, spec)
}

func parseArgs(args []string) (options, error) {
	opts := options{grace: defaultGrace}
	hasDelay := false
	setDelay := func(d time.Duration, source string) error {
		if hasDelay {
			return fmt.Errorf("multiple durations specified; pass only one of a positional time, -seconds, or -hours")
		}
		if d < 0 {
			return fmt.Errorf("invalid %s: duration cannot be negative", source)
		}
		opts.delay = d
		hasDelay = true
		return nil
	}

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-h", "-help", "--help":
			opts.help = true
		case "-seconds", "--seconds":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("-seconds requires a number of seconds")
			}
			d, err := parseUnitDuration(args[i+1], time.Second, "seconds")
			if err != nil {
				return opts, err
			}
			if err := setDelay(d, "seconds"); err != nil {
				return opts, err
			}
			i++
		case "-hours", "--hours":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("-hours requires a number of hours")
			}
			d, err := parseUnitDuration(args[i+1], time.Hour, "hours")
			if err != nil {
				return opts, err
			}
			if err := setDelay(d, "hours"); err != nil {
				return opts, err
			}
			i++
		case "-grace", "--grace":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("-grace requires a number of seconds (default 10)")
			}
			d, err := parseGraceDuration(args[i+1])
			if err != nil {
				return opts, err
			}
			opts.grace = d
			i++
		case "-reboot", "--reboot", "-restart", "--restart":
			opts.reboot = true
		case "-background", "--background", "-bg":
			opts.background = true
		case "-cancel", "--cancel":
			opts.cancel = true
		case "-worker", "--worker":
			opts.worker = true
		case "-pipe":
			// main.go appends `-pipe <data>` when stdin is a pipe; shutdown takes no input.
			if i+1 < len(args) {
				i++
			}
		default:
			if strings.HasPrefix(args[i], "-") {
				return opts, fmt.Errorf("unknown option %q; run `v shutdown -h` for help", args[i])
			}
			d, err := parseFlexibleDuration(args[i], true)
			if err != nil {
				return opts, fmt.Errorf("invalid duration %q: use seconds (e.g. 60) or hours (e.g. 2h)", args[i])
			}
			if err := setDelay(d, "argument"); err != nil {
				return opts, err
			}
		}
	}
	return opts, nil
}

func parseUnitDuration(raw string, unit time.Duration, label string) (time.Duration, error) {
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0, fmt.Errorf("invalid %s %q: use a non-negative number", label, raw)
	}
	ns := value * float64(unit)
	if ns > float64(math.MaxInt64) {
		return 0, fmt.Errorf("invalid %s %q: duration is too large", label, raw)
	}
	return time.Duration(ns), nil
}

func parseFlexibleDuration(raw string, allowZero bool) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("empty duration")
	}
	if value, err := strconv.ParseFloat(raw, 64); err == nil {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || (!allowZero && value == 0) {
			return 0, fmt.Errorf("duration must be non-negative")
		}
		ns := value * float64(time.Second)
		if ns > float64(math.MaxInt64) {
			return 0, fmt.Errorf("duration is too large")
		}
		return time.Duration(ns), nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, err
	}
	if d < 0 || (!allowZero && d == 0) {
		return 0, fmt.Errorf("duration must be non-negative")
	}
	return d, nil
}

func parseGraceDuration(raw string) (time.Duration, error) {
	return parseFlexibleDuration(raw, true)
}

func runScheduled(opts options, spec commandSpec) error {
	pid := os.Getpid()
	if err := writePIDFile(pid); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not write PID file: %v\n", err)
	}
	defer removePIDFileIfMatch(pid)

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	action := actionName(opts.reboot)
	verb := strings.ToLower(action)
	live := term.IsTerminal(int(os.Stdout.Fd()))

	fmt.Printf("🕒 %s scheduled", action)
	if opts.delay > 0 {
		fmt.Printf(" in %s", formatDurationHuman(opts.delay))
	}
	fmt.Printf(" (using %s)\n", spec.String())
	if opts.grace > 0 {
		fmt.Printf("⚠️  A %s safety countdown runs before %s; press Ctrl+C to cancel.\n", formatDurationHuman(opts.grace), verb)
	} else {
		fmt.Println("Press Ctrl+C to cancel.")
	}

	if opts.delay > 0 {
		fmt.Printf("⏳ Waiting %s before the safety countdown...\n", formatDurationHuman(opts.delay))
		if err := waitCountdown(os.Stdout, opts.delay, sigCh, live, action); err != nil {
			if errors.Is(err, errCanceled) {
				fmt.Println("❎ Canceled. The system will not be affected.")
				return nil
			}
			return err
		}
	}

	if opts.grace > 0 {
		fmt.Printf("⚠️  %s starting in %s...\n", action, formatDurationHuman(opts.grace))
		if err := waitCountdown(os.Stdout, opts.grace, sigCh, live, action); err != nil {
			if errors.Is(err, errCanceled) {
				fmt.Println("❎ Canceled. The system will not be affected.")
				return nil
			}
			return err
		}
	}

	fmt.Printf("🚀 Executing %s now...\n", verb)
	return executeCommand(spec)
}

func waitCountdown(w io.Writer, d time.Duration, sig <-chan os.Signal, live bool, action string) error {
	if d <= 0 {
		return nil
	}
	deadline := time.Now().Add(d)
	lastPrinted := int64(-1)
	printed := false

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			if live && printed {
				fmt.Fprintln(w)
			}
			return nil
		}

		secs := int64(math.Ceil(remaining.Seconds()))
		shouldPrint := secs != lastPrinted
		if !live {
			shouldPrint = secs != lastPrinted && (lastPrinted == -1 || secs <= 10 || secs%60 == 0)
		}
		if shouldPrint {
			clock := formatClock(time.Duration(secs) * time.Second)
			if live {
				fmt.Fprintf(w, "\r⌛ %s in %s   ", action, clock)
			} else {
				fmt.Fprintf(w, "[%s] %s in %s\n", time.Now().Format("15:04:05"), action, clock)
			}
			lastPrinted = secs
			printed = true
		}

		wait := time.Until(deadline)
		if wait > time.Second {
			wait = time.Second
		}
		timer := time.NewTimer(wait)
		select {
		case <-sig:
			timer.Stop()
			if live && printed {
				fmt.Fprintln(w)
			}
			return errCanceled
		case <-timer.C:
		}
	}
}

func formatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	secs := int64((d + time.Second - 1) / time.Second)
	h := secs / 3600
	m := (secs % 3600) / 60
	sec := secs % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
}

func formatDurationHuman(d time.Duration) string {
	if d < time.Second {
		return d.String()
	}
	if d%time.Second != 0 {
		return d.Round(time.Second).String()
	}
	return d.String()
}

func actionName(reboot bool) string {
	if reboot {
		return "Restart"
	}
	return "Shutdown"
}

func executeCommand(spec commandSpec) error {
	cmd := exec.Command(spec.Path, spec.Args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return fmt.Errorf("failed to run %s: %w (%s)", spec.String(), err, detail)
		}
		return fmt.Errorf("failed to run %s: %w (administrator/root privileges may be required)", spec.String(), err)
	}
	return nil
}

func startBackground(opts options) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot locate executable for background mode: %w", err)
	}
	logPath, err := stateFilePath("shutdown.log")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0700); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return fmt.Errorf("failed to open background log: %w", err)
	}

	workerArgs := []string{
		"shutdown",
		"-worker",
		"-seconds", strconv.FormatFloat(opts.delay.Seconds(), 'f', -1, 64),
		"-grace", strconv.FormatFloat(opts.grace.Seconds(), 'f', -1, 64),
	}
	if opts.reboot {
		workerArgs = append(workerArgs, "-reboot")
	}

	cmd := exec.Command(exe, workerArgs...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := detachProcess(cmd); err != nil {
		logFile.Close()
		return err
	}
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return fmt.Errorf("failed to start background shutdown task: %w", err)
	}

	pid := cmd.Process.Pid
	if err := writePIDFile(pid); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not write PID file: %v\n", err)
	}
	_ = cmd.Process.Release()
	_ = logFile.Close()

	action := actionName(opts.reboot)
	fmt.Printf("🕒 %s scheduled in background", action)
	if opts.delay > 0 {
		fmt.Printf(" (delay %s", formatDurationHuman(opts.delay))
		if opts.grace > 0 {
			fmt.Printf(" + %s safety countdown", formatDurationHuman(opts.grace))
		}
		fmt.Print(")")
	} else if opts.grace > 0 {
		fmt.Printf(" (%s safety countdown)", formatDurationHuman(opts.grace))
	}
	fmt.Printf("\n   PID: %d\n   Log: %s\n   Cancel with: v shutdown -cancel\n", pid, logPath)
	return nil
}

func cancelScheduled() error {
	pid, err := readPIDFile()
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("ℹ️  No scheduled shutdown is running.")
			return nil
		}
		return fmt.Errorf("failed to read PID file: %w", err)
	}
	if err := terminateProcess(pid); err != nil {
		removePIDFileIfMatch(pid)
		fmt.Printf("ℹ️  No active scheduled shutdown found (removed stale PID %d).\n", pid)
		return nil
	}
	removePIDFileIfMatch(pid)
	fmt.Printf("✅ Canceled scheduled shutdown (PID %d).\n", pid)
	return nil
}

func stateFilePath(name string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to locate home directory: %w", err)
	}
	return filepath.Join(home, ".v_tools", name), nil
}

func writePIDFile(pid int) error {
	path, err := stateFilePath("shutdown.pid")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strconv.Itoa(pid)+"\n"), 0600)
}

func readPIDFile() (int, error) {
	path, err := stateFilePath("shutdown.pid")
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, fmt.Errorf("invalid PID file %s", path)
	}
	return pid, nil
}

func removePIDFileIfMatch(pid int) {
	path, err := stateFilePath("shutdown.pid")
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	found, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || found != pid {
		return
	}
	_ = os.Remove(path)
}

func (s *Shutdown) printHelp() {
	color.Println("<gray>--------------------------------------------------</>")
	color.Printf("<fg=cyan;op=bold>shutdown - Scheduled Shutdown / Restart v%s</>\n\n", s.version)
	color.Println("Schedule a system shutdown or restart after a countdown, with a final safety countdown.")
	color.Println()
	color.Println("<fg=magenta;op=bold>Usage:</>")
	color.Println("  v shutdown                     Shutdown after the default 10s safety countdown")
	color.Println("  v shutdown 60                  Shutdown after 60 seconds (+ 10s safety countdown)")
	color.Println("  v shutdown -hours 2            Shutdown after 2 hours (+ 10s safety countdown)")
	color.Println("  v shutdown 60 <green>-reboot</>       Restart after 60 seconds")
	color.Println("  v shutdown 3600 <green>-background</> Run the countdown in the background")
	color.Println("  v shutdown <green>-cancel</>          Cancel a scheduled shutdown/restart")
	color.Println()
	color.Println("<fg=magenta;op=bold>Options:</>")
	color.Println("  <green>-seconds</> <n>             Delay in seconds (decimals allowed)")
	color.Println("  <green>-hours</> <n>               Delay in hours (decimals allowed)")
	color.Println("  <green>-grace</> <seconds>         Final safety countdown before acting (default 10)")
	color.Println("  <green>-reboot</>                  Restart instead of shutting down")
	color.Println("  <green>-background</>, <green>-bg</>       Run in the background and return immediately")
	color.Println("  <green>-cancel</>                  Cancel a scheduled shutdown/restart")
	color.Println("  <green>-h</>                       Show this help")
	color.Println()
	color.Println("<fg=magenta;op=bold>Platform Probing:</>")
	color.Println("  <green>macOS</>     shutdown -h/-r now")
	color.Println("  <green>Linux</>     shutdown, then systemctl, then poweroff/reboot")
	color.Println("  <green>Windows</>   shutdown.exe /s|/r /t 0")
	color.Println("  <green>Android</>   svc power shutdown/reboot when available (usually needs root)")
	color.Println("  <green>Other</>     reported as unsupported when no command is available")
	color.Println()
	color.Println("<fg=magenta;op=bold>Examples:</>")
	color.Println("  <gray># Cancelable shutdown in 5 minutes</>")
	color.Println("  v shutdown 300")
	color.Println()
	color.Println("  <gray># Restart in 2 hours</>")
	color.Println("  v shutdown -hours 2 -reboot")
	color.Println()
	color.Println("  <gray># Leave it running in the background</>")
	color.Println("  v shutdown 600 -background")
	color.Println()
	color.Println("<fg=magenta;op=bold>Notes:</>")
	color.Println("  The countdown runs in the foreground by default; press <green>Ctrl+C</> to cancel.")
	color.Println("  In background mode, the log is <green>~/.v_tools/shutdown.log</>.")
	color.Println("  <gray>Background tasks can be stopped with `v shutdown -cancel`.</>")
	color.Println("<gray>--------------------------------------------------</>")
}
