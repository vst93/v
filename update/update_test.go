package updater

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageInfo(t *testing.T) {
	info, err := packageInfo("windows", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if info.Filename != "v-windows-amd64.zip" || info.BinaryFile != "v.exe" {
		t.Fatalf("unexpected Windows package info: %+v", info)
	}

	if _, err := packageInfo("linux", "386"); err == nil {
		t.Fatal("expected unsupported architecture error")
	}
}

func TestExtractBinary(t *testing.T) {
	workDir := t.TempDir()
	archivePath := filepath.Join(workDir, "release.zip")
	archiveFile, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(archiveFile)
	entry, err := archive.Create("v")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("binary-content")); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := archiveFile.Close(); err != nil {
		t.Fatal(err)
	}

	extracted, err := extractBinary(archivePath, "v", workDir)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(extracted)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "binary-content" {
		t.Fatalf("unexpected extracted content %q", content)
	}
}

func TestVerifyChecksum(t *testing.T) {
	archive := []byte("release archive")
	digest := sha256.Sum256(archive)
	checksum := hex.EncodeToString(digest[:]) + "  v-linux-amd64.zip\n"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/checksum" {
			_, _ = w.Write([]byte(checksum))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	archivePath := filepath.Join(t.TempDir(), "archive.zip")
	if err := os.WriteFile(archivePath, archive, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyChecksum(server.Client(), server.URL+"/checksum", archivePath); err != nil {
		t.Fatalf("valid checksum rejected: %v", err)
	}

	if err := os.WriteFile(archivePath, []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyChecksum(server.Client(), server.URL+"/checksum", archivePath); err == nil {
		t.Fatal("tampered archive passed checksum verification")
	}
}

func TestInstallationNotice(t *testing.T) {
	notice := installationNotice("/opt/homebrew/Cellar/v/1.2.3/bin/v")
	if !strings.Contains(notice, "brew upgrade v") {
		t.Fatalf("Homebrew notice missing upgrade command: %q", notice)
	}
}

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{"--help"})
	if err != nil || !opts.help {
		t.Fatalf("help was not parsed: %+v, %v", opts, err)
	}
	if _, err := parseArgs([]string{"-force"}); err == nil {
		t.Fatal("expected unknown option error")
	}
}
