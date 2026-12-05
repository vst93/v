//go:build linux && !android

package plugin_lcwpm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNativeCodexResponses(t *testing.T) {
	binary := os.Getenv("V_LCWPM_TEST_BINARY")
	if binary == "" {
		t.Skip("set V_LCWPM_TEST_BINARY to a built v executable for the native Codex integration")
	}
	cli, err := inspectCodex()
	if err != nil {
		t.Fatal(err)
	}
	binary, err = filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := t.TempDir()
	testCodexDir := filepath.Join(root, "codex")
	if err := os.Mkdir(testCodexDir, 0700); err != nil {
		t.Fatal(err)
	}
	codexConfig := filepath.Join(testCodexDir, "config.toml")
	codexAuth := filepath.Join(testCodexDir, "auth.json")
	writeFixture(t, codexConfig, "check_for_update_on_startup=false\n")
	writeFixture(t, codexAuth, `{"OPENAI_API_KEY":"official-test-key"}`)

	received := make(chan string, 6)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model     string           `json:"model"`
			Stream    bool             `json:"stream"`
			Tools     []map[string]any `json:"tools"`
			Input     []map[string]any `json:"input"`
			Reasoning struct {
				Effort string `json:"effort"`
			} `json:"reasoning"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode mock request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		provider := strings.Split(r.URL.Path, "/")[1]
		valid := r.URL.Path == "/"+provider+"/v1/responses" && body.Model == "fixture/same-model" &&
			body.Stream && r.Header.Get("X-Lc-Fixture") == "secret-header-"+provider
		switch provider {
		case "one":
			valid = valid && r.Header.Get("Authorization") == "Bearer secret-one" && body.Reasoning.Effort == "high"
		case "two":
			valid = valid && r.Header.Get("Authorization") == "Token secret-two"
		case "azure":
			valid = valid && r.Header.Get("Authorization") == "" && r.Header.Get("api-key") == "secret-azure" &&
				r.URL.Query().Get("api-version") == "v1"
		default:
			valid = false
		}
		if !valid {
			t.Error("native Codex sent unexpected route, model, streaming mode or authentication")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		finished := slices.ContainsFunc(body.Input, func(item map[string]any) bool {
			return item["type"] == "function_call_output" && item["call_id"] == "call_fixture"
		})
		if !finished {
			if !slices.ContainsFunc(body.Tools, func(tool map[string]any) bool { return tool["name"] == "exec_command" }) {
				t.Error("exec_command missing from requested tools")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			received <- provider
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		streamFixture(t, w, body.Model, finished)
	}))
	defer server.Close()

	path := configFixture(t, fmt.Sprintf(`{"providers":{
		"one":{"api":"openai-responses","baseUrl":%q,"apiKey":"secret-one","headers":{"X-Lc-Fixture":"secret-header-one"},"models":[{"id":"fixture/same-model","reasoning":true,"thinkingLevelMap":{"medium":"high"}}]},
		"two":{"api":"openai-responses","baseUrl":%q,"headers":{"Authorization":"Token secret-two","X-Lc-Fixture":"secret-header-two"},"models":[{"id":"fixture/same-model"}]},
		"azure":{"api":"azure-openai-responses","baseUrl":%q,"apiKey":"secret-azure","headers":{"X-Lc-Fixture":"secret-header-azure"},"models":[{"id":"fixture/same-model"}]}
	}}`, server.URL+"/one/v1", server.URL+"/two/v1", server.URL+"/azure/v1"), `{}`)
	paths := []string{path, filepath.Join(filepath.Dir(path), "auth.json"), codexConfig, codexAuth}
	original := make(map[string][]byte)
	for _, path := range paths {
		original[path], err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
	}

	type session struct {
		command *exec.Cmd
		out     *bytes.Buffer
	}
	sessions := make(map[string]session)
	defer func() {
		cancel()
		for _, session := range sessions {
			if session.command.ProcessState == nil {
				cancel()
				session.command.Wait()
			}
		}
	}()
	for index, provider := range []string{"one", "two", "azure"} {
		alias := []string{"lc", "lcwpm", "lc"}[index]
		args := []string{alias, "--config", path}
		if provider == "one" {
			args = append(args, "--thinking", "medium")
		}
		args = append(args, provider+"/fixture/same-model", "--",
			"exec", "--skip-git-repo-check", "--json", "--ephemeral", "Run the fixture command.")
		cmd := exec.CommandContext(ctx, binary, args...)
		cmd.Dir = root
		for _, entry := range os.Environ() {
			name, _, _ := strings.Cut(entry, "=")
			switch {
			case name == "HOME", name == "CODEX_HOME", name == "OPENAI_API_KEY", name == "CODEX_API_KEY",
				strings.HasPrefix(name, "AZURE_OPENAI_"), strings.HasSuffix(strings.ToUpper(name), "_PROXY"):
			default:
				cmd.Env = append(cmd.Env, entry)
			}
		}
		cmd.Env = append(cmd.Env, "HOME="+root, "CODEX_HOME="+testCodexDir)
		out := new(bytes.Buffer)
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		sessions[provider] = session{cmd, out}
	}
	seen := make(map[string]bool)
	for range sessions {
		select {
		case provider := <-received:
			if seen[provider] {
				t.Fatal("received duplicate first request while sessions were blocked")
			}
			seen[provider] = true
			cmd := sessions[provider].command
			proc := filepath.Join("/proc", strconv.Itoa(cmd.Process.Pid))
			executable, err := os.Readlink(filepath.Join(proc, "exe"))
			if err != nil || executable != cli.path {
				t.Fatalf("pid %d did not become native Codex: %q %v", cmd.Process.Pid, executable, err)
			}
			argv, err := os.ReadFile(filepath.Join(proc, "cmdline"))
			if err != nil || strings.Contains(string(argv), "secret-") || strings.Contains(string(argv), "official-test-key") {
				t.Fatal("could not verify secret-free argv")
			}
		case <-ctx.Done():
			t.Fatal("timed out waiting for the three concurrent native sessions")
		}
	}
	// Give the three sessions permission to receive the mock response.
	close(release)
	for provider, session := range sessions {
		if err := session.command.Wait(); err != nil {
			t.Errorf("%s exited with %v", provider, err)
		}
		if output := session.out.String(); !strings.Contains(output, "fixture done") ||
			!strings.Contains(output, `"aggregated_output":"lc-tool"`) ||
			strings.Contains(output, "secret-") || strings.Contains(output, "official-test-key") {
			t.Errorf("%s did not complete the streamed tool call or exposed credentials", provider)
		}
	}
	for path, before := range original {
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(before, after) {
			t.Errorf("config changed at %s", path)
		}
	}
}

func streamFixture(t *testing.T, w http.ResponseWriter, model string, done bool) {
	t.Helper()
	var item map[string]any
	if done {
		item = map[string]any{"id": "msg_fixture", "type": "message", "role": "assistant", "status": "completed",
			"content": []any{map[string]any{"type": "output_text", "text": "fixture done", "annotations": []any{}}}}
	} else {
		item = map[string]any{"id": "fc_fixture", "type": "function_call", "call_id": "call_fixture", "name": "exec_command",
			"arguments": `{"cmd":"printf lc-tool"}`, "status": "completed"}
	}
	response := map[string]any{"id": fmt.Sprintf("resp_%t", done), "object": "response", "model": model, "status": "completed",
		"output": []any{item}, "usage": map[string]any{"input_tokens": 10, "output_tokens": 10, "total_tokens": 20}}
	w.Header().Set("Content-Type", "text/event-stream")
	send := func(kind string, data map[string]any) {
		data["type"] = kind
		encoded, err := json.Marshal(data)
		if err != nil {
			t.Error(err)
			return
		}
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, encoded)
		w.(http.Flusher).Flush()
	}
	send("response.created", map[string]any{"response": map[string]any{"id": response["id"], "output": []any{}}})
	send("response.output_item.added", map[string]any{"output_index": 0, "item": item})
	send("response.output_item.done", map[string]any{"output_index": 0, "item": item})
	send("response.completed", map[string]any{"response": response})
}
