package plugin_shutdown

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{"-seconds", "30", "-reboot", "-background"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opts.delay != 30*time.Second || !opts.reboot || !opts.background || opts.grace != defaultGrace {
		t.Fatalf("unexpected options: %+v", opts)
	}

	opts, err = parseArgs([]string{"-hours", "1.5"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opts.delay != 90*time.Minute {
		t.Fatalf("delay = %s, want 90m", opts.delay)
	}

	opts, err = parseArgs([]string{"90"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opts.delay != 90*time.Second {
		t.Fatalf("delay = %s, want 90s", opts.delay)
	}
}

func TestParseArgsRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"-seconds", "-1"},
		{"-hours", "abc"},
		{"-seconds"},
		{"-grace", "x"},
		{"-unknown"},
		{"10", "20"},
	} {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("parseArgs(%v) accepted invalid input", args)
		}
	}
}

func TestResolveCommandProbesPlatforms(t *testing.T) {
	okLookup := func(names []string, fallbacks []string) (string, error) {
		return "/usr/bin/" + names[0], nil
	}
	missing := func(names []string, fallbacks []string) (string, error) {
		return "", fmt.Errorf("none of %s found", strings.Join(names, ", "))
	}

	spec, err := resolveCommand("linux", false, okLookup)
	if err != nil {
		t.Fatalf("linux resolved with error: %v", err)
	}
	if spec.Path != "/usr/bin/shutdown" || strings.Join(spec.Args, " ") != "-h now" {
		t.Fatalf("unexpected linux spec: %+v", spec)
	}

	spec, err = resolveCommand("windows", true, okLookup)
	if err != nil {
		t.Fatalf("windows resolved with error: %v", err)
	}
	if spec.Path != "/usr/bin/shutdown.exe" || strings.Join(spec.Args, " ") != "/r /t 0" {
		t.Fatalf("unexpected windows spec: %+v", spec)
	}

	spec, err = resolveCommand("darwin", true, okLookup)
	if err != nil {
		t.Fatalf("darwin resolved with error: %v", err)
	}
	if strings.Join(spec.Args, " ") != "-r now" {
		t.Fatalf("unexpected darwin spec: %+v", spec)
	}

	if _, err := resolveCommand("plan9", false, okLookup); err == nil {
		t.Fatal("unsupported platform resolved without error")
	}
	if _, err := resolveCommand("linux", false, missing); err == nil {
		t.Fatal("linux without any shutdown command resolved without error")
	}
}

func TestFormatClock(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, "00:00:00"},
		{time.Second, "00:00:01"},
		{61 * time.Second, "00:01:01"},
		{3661 * time.Second, "01:01:01"},
		{-time.Second, "00:00:00"},
	}
	for _, c := range cases {
		if got := formatClock(c.in); got != c.want {
			t.Errorf("formatClock(%s) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestWaitCountdownCanBeCanceled(t *testing.T) {
	sig := make(chan os.Signal, 1)
	sig <- os.Interrupt
	start := time.Now()
	var out strings.Builder
	err := waitCountdown(&out, 30*time.Second, sig, false, "Shutdown")
	if err != errCanceled {
		t.Fatalf("waitCountdown returned %v, want errCanceled", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("waitCountdown did not stop promptly on cancel")
	}
	if !strings.Contains(out.String(), "Shutdown") {
		t.Errorf("countdown output missing action: %q", out.String())
	}
}

func TestLookupFindsShutdownCommand(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	if _, err := defaultLookup([]string{"sh"}, nil); err != nil {
		t.Fatalf("defaultLookup failed for sh: %v", err)
	}
}
