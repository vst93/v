package plugin_lcwpm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func configFixture(t *testing.T, models, auth string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "Pi 配置")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "models.json")
	writeFixture(t, path, models)
	if auth != "" {
		writeFixture(t, filepath.Join(dir, "auth.json"), auth)
	}
	return path
}

func writeFixture(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func modelFixture(t *testing.T, config *configuration, id modelID) *ResolvedModel {
	t.Helper()
	for _, model := range config.models {
		if model.ID == id {
			return model
		}
	}
	t.Fatalf("missing model %s", id)
	return nil
}

func TestPiDefaults(t *testing.T) {
	t.Setenv("PROXY_KEY", "fixture-secret")
	path := configFixture(t, `{
		// Pi accepts comments.
		"providers":{"proxy":{"baseUrl":"https://example.invalid/v1","api":"openai-responses","apiKey":"${PROXY_KEY}","models":[
			{"id":"example-model"},
			{"id":"example-reasoning","reasoning":true,"contextWindow":256000},
			{"id":"tag/Nested/Model","reasoning":false,"cost":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0},"thinkingLevelMap":{"off":null},"unknown":"ignored"},
			{"id":"bad-window","contextWindow":0},
			{"id":"bad-type","reasoning":"false"},
			{"id":"null-value","baseUrl":null},
			{"id":"empty-name","name":""}
		]}}
	}`, "")
	config, err := loadConfiguration(path)
	if err != nil {
		t.Fatal(err)
	}
	// Projected modelFromJson output from Pi v1.8.0 for the minimal model.
	const golden = `{"id":"example-model","name":"example-model","api":"openai-responses","baseUrl":"https://example.invalid/v1","reasoning":false,"input":["text"],"contextWindow":128000,"maxTokens":16384,"cost":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0}}`
	m := modelFixture(t, config, modelID{"proxy", "example-model"})
	actual := map[string]any{
		"id": m.ID.Model, "name": m.Name.Value, "api": m.API.Value, "baseUrl": m.BaseURL.Value,
		"reasoning": m.Reasoning.Value, "input": m.Input.Value, "contextWindow": m.ContextWindow.Value,
		"maxTokens": m.MaxTokens.Value, "cost": m.Cost.Value,
	}
	got, err := json.Marshal(actual)
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	if json.Unmarshal(got, &a) != nil || json.Unmarshal([]byte(golden), &b) != nil || !reflect.DeepEqual(a, b) {
		t.Errorf("effective model = %s\nwant %s", got, golden)
	}
	if !m.launchable() || m.API.Source != inherited || m.Name.Source != defaulted || m.Reasoning.Source != defaulted {
		t.Errorf("minimal model status %s", m.status())
	}
	reasoning := modelFixture(t, config, modelID{"proxy", "example-reasoning"})
	if !reasoning.launchable() || reasoning.Reasoning != supplied(true, explicit) || reasoning.ContextWindow != supplied(int64(256000), explicit) {
		t.Errorf("reasoning model status %s", reasoning.status())
	}
	tagged := modelFixture(t, config, modelID{"proxy", "tag/Nested/Model"})
	if v, ok := tagged.ThinkingLevelMap.Value["off"]; !ok || v != nil || tagged.Reasoning != supplied(false, explicit) ||
		!tagged.launchable() || string(tagged.Cost.Value["input"]) != "0" {
		t.Errorf("explicit false, null thinking level or zero cost was lost")
	}
	for _, id := range []string{"bad-window", "null-value", "empty-name"} {
		if m := modelFixture(t, config, modelID{"proxy", id}); m.launchable() {
			t.Errorf("%s was launchable", id)
		}
	}
	if m := modelFixture(t, config, modelID{"proxy", "bad-type"}); !m.launchable() || len(m.warnings) == 0 {
		t.Errorf("invalid reasoning metadata should be advisory: %s", m.status())
	}
}

func TestBuiltInAndExplicitLayers(t *testing.T) {
	path := configFixture(t, `{"providers":{
		"openai":{"apiKey":"test-key","headers":{"X-Common":"provider","X-Both":"provider"},
			"compat":{"supportsStrictMode":true},"modelOverrides":{
				"gpt-5":{"reasoning":false,"contextWindow":65000,"headers":{"x-both":"override"},"cost":{"input":0}},
				"gpt-5.5":{"name":"ignored in explicit replacement"},"unknown-id":{"name":"ignored"}
			},
			"models":[{"id":"gpt-5.5","headers":{"x-both":"model"},"compat":{"supportsToolSearch":true}}]
		},
		"same":{"api":"openai-completions","baseUrl":"https://example.invalid","apiKey":"test-key","models":[
			{"id":"gpt-5.5","name":"First","headers":{"X-Duplicate":"first"}},
			{"id":"gpt-5.5","name":"Second","api":"openai-responses","baseUrl":"https://model.invalid/v1","headers":{"X-Duplicate":"second"}}
		]}
	}}`, "")
	config, err := loadConfiguration(path)
	if err != nil {
		t.Fatal(err)
	}
	builtIn := modelFixture(t, config, modelID{"openai", "gpt-5"})
	if builtIn.API != supplied("openai-responses", builtin) || builtIn.ContextWindow != supplied(int64(65000), explicit) ||
		builtIn.Reasoning != supplied(false, explicit) || builtIn.Headers.Value["x-both"] != "override" ||
		string(builtIn.Cost.Value["input"]) != "0" || string(builtIn.Cost.Value["output"]) != "10" {
		t.Error("built-in override did not preserve the remaining catalog fields")
	}
	replaced := modelFixture(t, config, modelID{"openai", "gpt-5.5"})
	if replaced.Name != supplied("gpt-5.5", defaulted) || replaced.ContextWindow != supplied(int64(128000), defaulted) ||
		replaced.BaseURL != supplied("https://api.openai.com/v1", builtin) || replaced.Headers.Value["x-both"] != "model" ||
		replaced.Headers.Value["x-common"] != "provider" || string(replaced.Compat.Value["supportsStrictMode"]) != "true" {
		t.Error("explicit model did not replace the built-in model while inheriting provider fields")
	}
	same := modelFixture(t, config, modelID{"same", "gpt-5.5"})
	if same.Name.Value != "Second" || same.API != supplied("openai-responses", explicit) ||
		same.BaseURL != supplied("https://model.invalid/v1", explicit) || same.Headers.Value["x-duplicate"] != "first" ||
		len(config.notes) != 1 {
		t.Error("duplicate model or explicit protocol and URL override resolved incorrectly")
	}
	for _, model := range []*ResolvedModel{replaced, same} {
		plan, err := buildLaunch(model, verifiedVersions[validatedCodex], nil, "")
		if err != nil || strings.Contains(strings.Join(plan.args, " "), "model_context_window") {
			t.Errorf("Pi's generic window should leave Codex's bundled model metadata intact: %v", err)
		}
	}
	for _, model := range config.models {
		if model.ID.Model == "unknown-id" || model.ID.Provider == "azure" {
			t.Errorf("unexpected model %s", model.ID)
		}
	}
}

func TestPiCredentialAndPathPrecedence(t *testing.T) {
	t.Setenv("LC_TEST_KEY", "env")
	t.Setenv("EMPTY_TEST_KEY", "")
	t.Setenv("OPENAI_API_KEY", "official-fixture")
	defaultPath := configFixture(t, `{"providers":{}}`, `{"proxy":{"type":"api_key","key":"wrong-directory"}}`)
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Dir(defaultPath))
	path := configFixture(t, `{"providers":{
		"proxy":{"baseUrl":"https://example.invalid","api":"openai-responses","apiKey":"unused","headers":{"X-Key":"a-$LC_TEST_KEY-$$-$!"},"models":[{"id":"m"}]},
		"missing":{"baseUrl":"https://example.invalid","api":"openai-responses","apiKey":"$UNSET_LCWPM_TEST_VAR","models":[{"id":"m"}]},
		"empty":{"baseUrl":"https://example.invalid","api":"openai-responses","apiKey":"${EMPTY_TEST_KEY}","models":[{"id":"m"}]},
		"literal":{"baseUrl":"https://example.invalid","api":"openai-responses","apiKey":"LC_TEST_KEY","models":[{"id":"m"}]},
		"openai":{"modelOverrides":{"gpt-5":{}}},
		"evil":{"baseUrl":"https://example.invalid","api":"openai-responses","apiKey":"$OPENAI_API_KEY","models":[{"id":"m"}]},
		"oauth":{"baseUrl":"https://example.invalid","api":"openai-responses","apiKey":"unused","models":[{"id":"m"}]},
		"command":{"baseUrl":"https://example.invalid","api":"openai-responses","apiKey":"!echo do-not-run","models":[{"id":"m"}]}
	}}`, `{"proxy":{"type":"api_key","key":"${TEST_KEY}","env":{"TEST_KEY":"stored-static","LC_TEST_KEY":"scoped"}},"oauth":{"type":"oauth","access":"NO_LEAK","refresh":"NO_LEAK"}}`)
	config, err := loadConfiguration(path)
	if err != nil {
		t.Fatal(err)
	}
	if config.pathSource != "--config" || config.authPath != filepath.Join(filepath.Dir(path), "auth.json") {
		t.Error("explicit configuration did not use its own directory")
	}
	if defaultConfig, err := loadConfiguration(""); err != nil || defaultConfig.path != defaultPath {
		t.Errorf("PI_CODING_AGENT_DIR did not resolve: %v", err)
	}
	proxy := modelFixture(t, config, modelID{"proxy", "m"})
	if proxy.auth.bearer != "stored-static" || proxy.auth.headers["x-key"] != "a-scoped-$-!" {
		t.Error("stored key, scoped env or escape handling differs")
	}
	if modelFixture(t, config, modelID{"literal", "m"}).auth.bearer != "LC_TEST_KEY" {
		t.Error("Pi 1.8.0 treats bare names as literals")
	}
	if modelFixture(t, config, modelID{"openai", "gpt-5"}).auth.bearer != "official-fixture" {
		t.Error("official provider environment fallback was not resolved")
	}
	for _, test := range []struct{ provider, reason string }{
		{"missing", "unset"}, {"empty", "empty"}, {"evil", "official"}, {"oauth", "not a reusable"}, {"command", "!command"},
	} {
		m := modelFixture(t, config, modelID{test.provider, "m"})
		if m.launchable() || !strings.Contains(m.status(), test.reason) || strings.Contains(m.status(), "NO_LEAK") {
			t.Errorf("provider %s status %s", test.provider, m.status())
		}
	}
	writeFixture(t, path, `{"providers":{}}`)
	reloaded, err := loadConfiguration(path)
	if err != nil || len(reloaded.models) != 0 {
		t.Errorf("models were not reloaded: %v", err)
	}
	writeFixture(t, path, `{"providers":%SENSITIVE}`)
	if _, err := loadConfiguration(path); err == nil || strings.Contains(err.Error(), "SENSITIVE") || !strings.Contains(err.Error(), "invalid JSON") {
		t.Errorf("invalid JSON report: %v", err)
	}
}

func TestLaunchMappingAndPassthrough(t *testing.T) {
	path := configFixture(t, `{"providers":{"prox.y\"":{"api":"openai-responses","baseUrl":"https://example.invalid/a%20b","apiKey":"SECRET_FIXTURE","headers":{"x-fixture":"HEADER_SECRET"},"models":[{"id":"Slash/雪=\"Quote","name":"[green] Name"}]}}}`, "")
	config, err := loadConfiguration(path)
	if err != nil {
		t.Fatal(err)
	}
	m := config.models[0]
	plan, err := buildLaunch(m, verifiedVersions[validatedCodex], []string{"exec", "-c", "model_reasoning_effort=low", "Hello"}, "")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(plan.args, " ")
	if strings.Contains(joined, "SECRET") || !strings.Contains(joined, `--model=Slash/雪="Quote`) {
		t.Error("model ID changed or credential appeared in argv")
	}
	if !strings.Contains(strings.Join(plan.env, "\n"), "=SECRET_FIXTURE") {
		t.Error("missing dedicated key environment variable")
	}
	for _, index := range []int{3, 5, 7} {
		var value map[string]any
		if _, err := toml.Decode(plan.args[index], &value); err != nil {
			t.Errorf("invalid TOML override: %v", err)
		}
	}
	for _, args := range [][]string{
		{"exec", "-mfoo"}, {"--model=foo"}, {"--oss"}, {"c", "-cmodel_providers={}"}, {"--remote=foo"},
		{"--config", "model_provider = 'asdf'"}, {"--config=openai_base_url='example'"}, {"-c", "\"model\"='foo'"},
	} {
		if validatePassthrough(args) == nil {
			t.Errorf("accepted conflicting args %v", args)
		}
	}
}

func TestThinkingChoices(t *testing.T) {
	path := configFixture(t, `{"providers":{"proxy":{
		"baseUrl":"https://example.invalid/v1","api":"openai-responses","apiKey":"fixture","models":[
			{"id":"custom","reasoning":true,"thinkingLevelMap":{"off":null,"minimal":"vendor-min","high":"medium","xhigh":"high"},
				"samplingParamsByThinkingLevel":{"high":{"temperature":0.1}},"compat":{"supportsDeveloperRole":false}},
			{"id":"gpt-5.5","reasoning":true,"thinkingLevelMap":{"max":"max"}},
			{"id":"plain","reasoning":false},
			{"id":"chat","api":"openai-completions","reasoning":true}
		]
	}}}`, "")
	config, err := loadConfiguration(path)
	if err != nil {
		t.Fatal(err)
	}
	custom := modelFixture(t, config, modelID{"proxy", "custom"})
	want := []thinkingChoice{{}, {"low", "low"}, {"medium", "medium"}, {"high", "medium"}, {"xhigh", "high"}}
	if got := thinkingChoices(custom); !slices.Equal(got, want) {
		t.Errorf("custom thinking choices = %v, want %v", got, want)
	}
	if !custom.launchable() || !slices.Contains(custom.warnings, "samplingParamsByThinkingLevel has no equivalent in Codex") ||
		!slices.Contains(custom.warnings, "compat.supportsDeveloperRole may differ from Codex Responses behavior") {
		t.Errorf("Responses model should be launchable with warnings: %s", custom.status())
	}
	if effort, warning := mappedThinking(custom, "off"); effort != "" || warning == "" {
		t.Error("Pi null mapping should fall back to Codex default")
	}
	effort, warning := mappedThinking(custom, "high")
	plan, err := buildLaunch(custom, verifiedVersions[validatedCodex], nil, effort)
	if err != nil || warning != "" || !slices.Contains(plan.args, `model_reasoning_effort="medium"`) {
		t.Errorf("failed to apply Pi high to Codex medium: %v", err)
	}
	known := modelFixture(t, config, modelID{"proxy", "gpt-5.5"})
	if got := thinkingChoices(known); !slices.Equal(got, []thinkingChoice{{}, {"low", "low"}, {"medium", "medium"}, {"high", "high"}}) {
		t.Errorf("known model choices = %v", got)
	}
	chat := modelFixture(t, config, modelID{"proxy", "chat"})
	chat.probe = probePassed
	for _, m := range []*ResolvedModel{chat, modelFixture(t, config, modelID{"proxy", "plain"})} {
		if !m.launchable() || len(thinkingChoices(m)) != 1 {
			t.Errorf("%s should launch with Codex default only", m.ID)
		}
	}
}

func TestUnsafeConfigFields(t *testing.T) {
	path := configFixture(t, `{"providers":{
		"bad/provider":{"api":"openai-responses","baseUrl":"https://example.invalid","apiKey":"key","models":[{"id":"one"}]},
		"bad-url":{"api":"openai-responses","apiKey":"key","models":[
			{"id":"file","baseUrl":"file:///etc/passwd"},
			{"id":"userinfo","baseUrl":"https://username:secret@evil.invalid"},
			{"id":"query","baseUrl":"https://evil.invalid/?key=secret"},
			{"id":"header","baseUrl":"https://example.invalid","headers":{"X-Fake":"a\r\nAuthorization: secret"}},
			{"id":"valid","baseUrl":"https://example.invalid"}
		]}
	}}`, "")
	config, err := loadConfiguration(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, model := range config.models {
		want := model.ID.Model == "valid"
		if model.launchable() != want || strings.Contains(model.status(), "secret") {
			t.Errorf("unexpected compatibility or redaction for %s", model.ID)
		}
	}
}

func TestProbeResponses(t *testing.T) {
	for _, test := range []struct {
		status int
		body   string
		result probeResult
	}{
		{200, `{"object":"response","id":"resp_test","output":[]}`, probePassed},
		{200, `{"data":[]}`, probeUnverified},
		{401, `{}`, probeUnverified},
		{429, `{}`, probeUnverified},
		{405, `{}`, probeUnsupported},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			data, err := io.ReadAll(r.Body)
			if err != nil || string(data) != `{"input":"Reply OK.","max_output_tokens":16,"model":"ns/model","store":false}` ||
				r.Header.Get("Authorization") != "Bearer fixture" || r.URL.Path != "/v1/responses" || r.Method != "POST" {
				t.Error("probe request differs from the minimal approved request")
			}
			w.WriteHeader(test.status)
			fmt.Fprint(w, test.body)
		}))
		m := &ResolvedModel{ID: modelID{"p", "ns/model"}, API: supplied("openai-completions", explicit),
			BaseURL: supplied(server.URL+"/v1/", explicit), auth: credential{bearer: "fixture"}}
		if result := probeResponses(context.Background(), m); result != test.result {
			t.Errorf("status %d yielded %q; want %q", test.status, result, test.result)
		}
		server.Close()
	}
}
