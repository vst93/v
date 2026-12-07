package updater

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	repositoryURL = "https://github.com/vst93/v"
	latestAPIURL  = "https://api.github.com/repos/vst93/v/releases/latest"
)

type updateOptions struct {
	help bool
}

type releaseInfo struct {
	TagName string `json:"tag_name"`
}

type downloadInfo struct {
	OS         string
	Arch       string
	Filename   string
	BinaryFile string
}

func Run(args []string, currentVersion string) error {
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	if opts.help {
		printHelp()
		return nil
	}

	executable, err := currentExecutable()
	if err != nil {
		return err
	}

	if notice := installationNotice(executable); notice != "" {
		fmt.Println(notice)
		return nil
	}
	if currentVersion == "" || currentVersion == "dev" {
		fmt.Println(localBuildNotice())
		return nil
	}

	platform, err := platformName()
	if err != nil {
		return err
	}
	info, err := packageInfo(platform, runtime.GOARCH)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 60 * time.Second}
	tag, err := resolveLatestVersion(client)
	if err != nil {
		return err
	}
	currentVersion = strings.TrimPrefix(strings.TrimSpace(currentVersion), "v")
	latestVersion := strings.TrimPrefix(tag, "v")
	if latestVersion == currentVersion {
		fmt.Printf("v %s is already the latest version.\n", currentVersion)
		return nil
	}

	fmt.Printf("Updating v %s -> %s (%s-%s)...\n", currentVersion, latestVersion, info.OS, info.Arch)
	workDir, err := os.MkdirTemp("", "v-update-")
	if err != nil {
		return fmt.Errorf("create update workspace: %w", err)
	}
	if runtime.GOOS != "windows" {
		defer os.RemoveAll(workDir)
	}

	zipPath := filepath.Join(workDir, info.Filename)
	downloadURL := repositoryURL + "/releases/download/" + tag + "/" + info.Filename
	if err := downloadFile(client, downloadURL, zipPath); err != nil {
		return err
	}
	if err := verifyChecksum(client, downloadURL+".sha256", zipPath); err != nil {
		return err
	}

	newBinary, err := extractBinary(zipPath, info.BinaryFile, workDir)
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		if err := scheduleWindowsReplacement(newBinary, executable, workDir); err != nil {
			return err
		}
		fmt.Printf("Update scheduled. v will be replaced after this process exits.\n")
		return nil
	}

	if err := replaceUnixBinary(newBinary, executable); err != nil {
		return err
	}
	fmt.Printf("Updated v to %s.\n", latestVersion)
	return nil
}

func parseArgs(args []string) (updateOptions, error) {
	var opts updateOptions
	for _, arg := range args {
		switch arg {
		case "-h", "-help", "--help":
			opts.help = true
		default:
			return opts, fmt.Errorf("unknown option %q; run `v update -h` for help", arg)
		}
	}
	return opts, nil
}

func printHelp() {
	fmt.Println("v update - Update v to the latest release")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  v update")
	fmt.Println()
	fmt.Println("The command updates binaries installed by the official release installer.")
	fmt.Println("Homebrew installations should be updated with:")
	fmt.Println("  brew update && brew upgrade v")
}

func currentExecutable() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("find current executable: %w", err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return "", fmt.Errorf("resolve current executable path: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	if _, err := os.Stat(executable); err != nil {
		return "", fmt.Errorf("stat current executable: %w", err)
	}
	return executable, nil
}

func installationNotice(executable string) string {
	if isHomebrewInstallation(executable) {
		return "This v installation is managed by Homebrew. Update it with:\n  brew update && brew upgrade v"
	}

	slashPath := filepath.ToSlash(executable)
	switch {
	case strings.Contains(slashPath, "/scoop/apps/v/"):
		return "This v installation is managed by Scoop. Update it with:\n  scoop update v"
	case strings.Contains(slashPath, "/chocolatey/bin/") || strings.Contains(slashPath, "/Chocolatey/bin/"):
		return "This v installation is managed by Chocolatey. Update it with:\n  choco upgrade v"
	}
	return ""
}

func isHomebrewInstallation(executable string) bool {
	slashPath := filepath.ToSlash(executable)
	if strings.Contains(slashPath, "/Cellar/v/") {
		return true
	}

	brew, err := exec.LookPath("brew")
	if err != nil {
		return false
	}
	prefix, err := exec.Command(brew, "--prefix", "v").Output()
	if err != nil {
		return false
	}
	brewPrefix := strings.TrimSpace(string(prefix))
	if brewPrefix == "" {
		return false
	}
	brewPrefix, _ = filepath.Abs(brewPrefix)
	if resolved, err := filepath.EvalSymlinks(brewPrefix); err == nil {
		brewPrefix = resolved
	}
	relative, err := filepath.Rel(filepath.Clean(brewPrefix), filepath.Clean(executable))
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func localBuildNotice() string {
	return "This v binary is a local development build and cannot be updated automatically. Install a release with:\n  /bin/bash -c \"$(curl -fsSL https://raw.githubusercontent.com/vst93/v/refs/heads/main/cmd/install.sh)\""
}

func platformName() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return "darwin", nil
	case "windows":
		return "windows", nil
	case "android":
		return "android", nil
	case "linux":
		if prefix := os.Getenv("PREFIX"); prefix != "" {
			if stat, err := os.Stat(filepath.Join(prefix, "bin")); err == nil && stat.IsDir() {
				return "android", nil
			}
		}
		return "linux", nil
	default:
		return "", fmt.Errorf("automatic update is not supported on %s; install the matching release manually", runtime.GOOS)
	}
}

func packageInfo(goos, goarch string) (downloadInfo, error) {
	switch goos + "-" + goarch {
	case "darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64", "android-amd64", "android-arm64", "windows-amd64":
		binaryFile := "v"
		if goos == "windows" {
			binaryFile = "v.exe"
		}
		return downloadInfo{
			OS:         goos,
			Arch:       goarch,
			Filename:   "v-" + goos + "-" + goarch + ".zip",
			BinaryFile: binaryFile,
		}, nil
	default:
		return downloadInfo{}, fmt.Errorf("no release package is available for %s-%s; install a supported build manually", goos, goarch)
	}
}

func resolveLatestVersion(client *http.Client) (string, error) {
	request, err := http.NewRequest(http.MethodGet, latestAPIURL, nil)
	if err != nil {
		return "", fmt.Errorf("create GitHub API request: %w", err)
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "v-updater")

	response, err := client.Do(request)
	var body []byte
	if err != nil {
		nativeErr := err
		body, err = externalFetch(latestAPIURL)
		if err != nil {
			return "", fmt.Errorf("reach GitHub API: native request failed: %v; curl/wget fallback failed: %w", nativeErr, err)
		}
	} else {
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(io.LimitReader(response.Body, 512))
			return "", fmt.Errorf("GitHub API returned %s: %s", response.Status, strings.TrimSpace(string(body)))
		}
		body, err = io.ReadAll(response.Body)
		if err != nil {
			return "", fmt.Errorf("read latest release response: %w", err)
		}
	}

	var release releaseInfo
	if err := json.Unmarshal(body, &release); err != nil {
		return "", fmt.Errorf("decode latest release response: %w", err)
	}
	if release.TagName == "" {
		return "", errors.New("GitHub API returned no latest release tag")
	}
	return release.TagName, nil
}

func downloadFile(client *http.Client, url, destination string) error {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create download request: %w", err)
	}
	request.Header.Set("User-Agent", "v-updater")
	response, err := client.Do(request)
	if err == nil {
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("download %s: server returned %s", url, response.Status)
		}

		file, err := os.Create(destination)
		if err != nil {
			return fmt.Errorf("create download file: %w", err)
		}
		if _, err := io.Copy(file, response.Body); err != nil {
			file.Close()
			return fmt.Errorf("write download file: %w", err)
		}
		if err := file.Close(); err != nil {
			return fmt.Errorf("close download file: %w", err)
		}
		return nil
	}

	if fallbackErr := externalDownload(url, destination); fallbackErr != nil {
		return fmt.Errorf("download %s: native request failed: %v; curl/wget fallback failed: %w", url, err, fallbackErr)
	}
	return nil
}

func verifyChecksum(client *http.Client, checksumURL, filename string) error {
	request, err := http.NewRequest(http.MethodGet, checksumURL, nil)
	if err != nil {
		return fmt.Errorf("create checksum request: %w", err)
	}
	request.Header.Set("User-Agent", "v-updater")
	response, err := client.Do(request)
	var body []byte
	if err != nil {
		nativeErr := err
		body, err = externalFetch(checksumURL)
		if err != nil {
			return fmt.Errorf("download checksum: native request failed: %v; curl/wget fallback failed: %w", nativeErr, err)
		}
	} else {
		defer response.Body.Close()
		if response.StatusCode == http.StatusNotFound {
			fmt.Println("Warning: release checksum is unavailable; continuing without checksum verification.")
			return nil
		}
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("download checksum: server returned %s", response.Status)
		}
		body, err = io.ReadAll(io.LimitReader(response.Body, 4096))
		if err != nil {
			return fmt.Errorf("read checksum: %w", err)
		}
	}
	fields := strings.Fields(string(body))
	if len(fields) == 0 || len(fields[0]) != sha256.Size*2 {
		return errors.New("release checksum has an invalid format")
	}
	expected, err := hex.DecodeString(fields[0])
	if err != nil || len(expected) != sha256.Size {
		return errors.New("release checksum is not valid SHA256")
	}

	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("open downloaded archive for checksum: %w", err)
	}
	hash := sha256.New()
	_, copyErr := io.Copy(hash, file)
	closeErr := file.Close()
	if copyErr != nil {
		return fmt.Errorf("calculate archive checksum: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close archive after checksum: %w", closeErr)
	}
	if !bytes.Equal(hash.Sum(nil), expected) {
		return errors.New("SHA256 verification failed; update aborted")
	}
	return nil
}

func externalFetch(url string) ([]byte, error) {
	var failures []string
	if curl, err := exec.LookPath("curl"); err == nil {
		command := exec.Command(curl, "-fsSL", "-A", "v-updater", url)
		if output, err := command.Output(); err == nil && len(output) > 0 {
			return output, nil
		} else if err != nil {
			failures = append(failures, "curl: "+err.Error())
		}
	}
	if wget, err := exec.LookPath("wget"); err == nil {
		command := exec.Command(wget, "-qO-", url)
		if output, err := command.Output(); err == nil && len(output) > 0 {
			return output, nil
		} else if err != nil {
			failures = append(failures, "wget: "+err.Error())
		}
	}
	if len(failures) == 0 {
		return nil, errors.New("curl or wget is required")
	}
	return nil, errors.New(strings.Join(failures, "; "))
}

func externalDownload(url, destination string) error {
	var failures []string
	if curl, err := exec.LookPath("curl"); err == nil {
		command := exec.Command(curl, "-fsSL", "-A", "v-updater", "-o", destination, url)
		if err := command.Run(); err == nil {
			if stat, statErr := os.Stat(destination); statErr == nil && stat.Size() > 0 {
				return nil
			}
		} else {
			failures = append(failures, "curl: "+err.Error())
		}
	}
	if wget, err := exec.LookPath("wget"); err == nil {
		command := exec.Command(wget, "-qO", destination, url)
		if err := command.Run(); err == nil {
			if stat, statErr := os.Stat(destination); statErr == nil && stat.Size() > 0 {
				return nil
			}
		} else {
			failures = append(failures, "wget: "+err.Error())
		}
	}
	if len(failures) == 0 {
		return errors.New("curl or wget is required")
	}
	return errors.New(strings.Join(failures, "; "))
}

func extractBinary(zipFilename, binaryName, workDir string) (string, error) {
	archive, err := zip.OpenReader(zipFilename)
	if err != nil {
		return "", fmt.Errorf("open release archive: %w", err)
	}
	defer archive.Close()

	for _, file := range archive.File {
		if filepath.Base(filepath.ToSlash(file.Name)) != binaryName || file.FileInfo().IsDir() {
			continue
		}
		output, err := os.CreateTemp(workDir, "v-binary-")
		if err != nil {
			return "", fmt.Errorf("create extracted binary: %w", err)
		}
		input, err := file.Open()
		if err != nil {
			output.Close()
			os.Remove(output.Name())
			return "", fmt.Errorf("open binary in release archive: %w", err)
		}
		_, copyErr := io.Copy(output, input)
		input.Close()
		closeErr := output.Close()
		if copyErr != nil {
			os.Remove(output.Name())
			return "", fmt.Errorf("extract binary: %w", copyErr)
		}
		if closeErr != nil {
			os.Remove(output.Name())
			return "", fmt.Errorf("close extracted binary: %w", closeErr)
		}
		if err := os.Chmod(output.Name(), 0o755); err != nil {
			os.Remove(output.Name())
			return "", fmt.Errorf("make extracted binary executable: %w", err)
		}
		return output.Name(), nil
	}
	return "", fmt.Errorf("release archive does not contain %s", binaryName)
}

func replaceUnixBinary(newBinary, executable string) error {
	targetDir := filepath.Dir(executable)
	localTemp, err := os.CreateTemp(targetDir, ".v-update-")
	if err == nil {
		localTempName := localTemp.Name()
		defer os.Remove(localTempName)
		if err := copyFile(newBinary, localTemp); err != nil {
			localTemp.Close()
			return err
		}
		if err := localTemp.Chmod(0o755); err != nil {
			localTemp.Close()
			return fmt.Errorf("set updated binary permissions: %w", err)
		}
		if err := localTemp.Close(); err != nil {
			return fmt.Errorf("close updated binary: %w", err)
		}
		if err := os.Rename(localTempName, executable); err != nil {
			return fmt.Errorf("replace current executable: %w", err)
		}
		return nil
	}

	sudo, lookPathErr := exec.LookPath("sudo")
	if lookPathErr != nil {
		return fmt.Errorf("cannot write %s and sudo is unavailable: %w", executable, err)
	}
	command := exec.Command(sudo, "mv", newBinary, executable)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("replace current executable with sudo: %w", err)
	}
	return nil
}

func escapeCmdPath(path string) string {
	return strings.ReplaceAll(path, "%", "%%")
}

func copyFile(source string, destination io.Writer) error {
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open extracted binary: %w", err)
	}
	defer input.Close()
	if _, err := io.Copy(destination, input); err != nil {
		return fmt.Errorf("copy extracted binary: %w", err)
	}
	return nil
}

func scheduleWindowsReplacement(newBinary, executable, workDir string) error {
	scriptFile, err := os.CreateTemp("", "v-update-replace-*.cmd")
	if err != nil {
		return fmt.Errorf("create Windows update helper: %w", err)
	}
	script := scriptFile.Name()
	if err := scriptFile.Close(); err != nil {
		os.Remove(script)
		return fmt.Errorf("close Windows update helper: %w", err)
	}

	executable = escapeCmdPath(executable)
	newBinary = escapeCmdPath(newBinary)
	workDir = escapeCmdPath(workDir)
	content := fmt.Sprintf("@echo off\r\n:wait\r\ndel /F /Q \"%s\" >nul 2>&1\r\nif exist \"%s\" goto wait\r\nmove /Y \"%s\" \"%s\" >nul\r\nif not exist \"%s\" exit /b 1\r\nrmdir /S /Q \"%s\" >nul 2>&1\r\ndel /F /Q \"%%~f0\" >nul 2>&1\r\n", executable, executable, newBinary, executable, executable, workDir)
	if err := os.WriteFile(script, []byte(content), 0o700); err != nil {
		os.Remove(script)
		return fmt.Errorf("write Windows update helper: %w", err)
	}

	command := exec.Command("cmd.exe", "/D", "/C", script)
	if err := command.Start(); err != nil {
		os.Remove(script)
		return fmt.Errorf("start Windows update helper: %w", err)
	}
	if err := command.Process.Release(); err != nil {
		return fmt.Errorf("detach Windows update helper: %w", err)
	}
	return nil
}
