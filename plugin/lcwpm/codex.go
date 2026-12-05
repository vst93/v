package plugin_lcwpm

import (
	"context"
	"debug/elf"
	"debug/macho"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type codexCLI struct {
	path, version string
	caps          codexCapabilities
}

var codexVersion = regexp.MustCompile(`^codex-cli ([0-9]+\.[0-9]+\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?)$`)

func inspectCodex() (codexCLI, error) {
	if err := launchSupported(); err != nil {
		return codexCLI{}, err
	}
	path, err := findCodex()
	if err != nil {
		return codexCLI{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	out, err := cmd.Output()
	if err != nil {
		return codexCLI{path: path}, errors.New("could not run native codex --version")
	}
	match := codexVersion.FindStringSubmatch(strings.TrimSpace(string(out)))
	if match == nil {
		return codexCLI{path: path}, errors.New("unrecognized native codex --version output")
	}
	info := codexCLI{path: path, version: match[1], caps: verifiedVersions[match[1]]}
	if info.caps.wireAPI == "" {
		return info, fmt.Errorf("Codex %s is unverified (verified version: %s)", info.version, validatedCodex)
	}
	return info, nil
}

func findCodex() (string, error) {
	foundWrapper := false
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		candidate := filepath.Join(dir, "codex")
		resolved, err := filepath.EvalSymlinks(candidate)
		if err != nil || !executable(resolved) {
			continue
		}
		if nativeBinary(resolved) {
			return resolved, nil
		}
		foundWrapper = true
		for _, known := range nativeInstallPaths(resolved) {
			if native, err := filepath.EvalSymlinks(known); err == nil && executable(native) && nativeBinary(native) {
				return native, nil
			}
		}
	}
	if foundWrapper {
		return "", errors.New("Codex found on PATH without a matching native binary; an npm wrapper may start Node. Install native Codex or expose its binary on PATH")
	}
	return "", errors.New("native Codex executable not found on PATH")
}

func nativeInstallPaths(wrapper string) []string {
	var paths []string
	if runtime.GOOS == "linux" && wrapper == "/usr/bin/codex" {
		paths = append(paths, "/usr/lib/openai-codex/bin/codex")
	}
	if !strings.HasSuffix(filepath.ToSlash(wrapper), "/node_modules/@openai/codex/bin/codex.js") {
		return paths
	}
	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	cpu := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	platform := runtime.GOOS + "-" + arch
	target := cpu + "-unknown-linux-musl"
	if runtime.GOOS == "darwin" {
		target = cpu + "-apple-darwin"
	}
	root := filepath.Dir(filepath.Dir(wrapper))
	for _, vendor := range []string{
		filepath.Join(root, "node_modules", "@openai", "codex-"+platform, "vendor"),
		filepath.Join(filepath.Dir(root), "codex-"+platform, "vendor"),
		filepath.Join(root, "vendor"),
	} {
		paths = append(paths,
			filepath.Join(vendor, target, "bin", "codex"),
			filepath.Join(vendor, target, "codex", "codex"),
		)
	}
	return paths
}

func executable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}

func nativeBinary(path string) bool {
	if runtime.GOOS == "linux" {
		file, err := elf.Open(path)
		if err != nil {
			return false
		}
		defer file.Close()
		machine := map[string]elf.Machine{"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64}[runtime.GOARCH]
		return machine != 0 && file.Machine == machine && file.Class == elf.ELFCLASS64 &&
			(file.Type == elf.ET_EXEC || file.Type == elf.ET_DYN) && file.Entry != 0
	}
	if runtime.GOOS == "darwin" {
		cpu := map[string]macho.Cpu{"amd64": macho.CpuAmd64, "arm64": macho.CpuArm64}[runtime.GOARCH]
		if file, err := macho.Open(path); err == nil {
			defer file.Close()
			return cpu != 0 && file.Cpu == cpu && file.Type == macho.TypeExec
		}
		if file, err := macho.OpenFat(path); err == nil {
			defer file.Close()
			for _, arch := range file.Arches {
				if cpu != 0 && arch.Cpu == cpu && arch.File.Type == macho.TypeExec {
					return true
				}
			}
		}
	}
	return false
}
