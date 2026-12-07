package plugin_lcwpm

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
)

// reportFixture builds a config with one launchable, one probeable and one
// unsupported model, plus a shared record for the grouping assertions.
func reportFixture(t *testing.T) *configuration {
	t.Helper()
	path := configFixture(t, `{"providers":{
		"responses":{"baseUrl":"https://example.invalid/v1","api":"openai-responses","apiKey":"test-key","models":[
			{"id":"launchable","name":"Launchable Model","reasoning":true}
		]},
		"completions":{"baseUrl":"https://example.invalid/v1","api":"openai-completions","apiKey":"test-key","models":[
			{"id":"probeable","name":"Probeable Model"}
		]},
		"messages":{"baseUrl":"https://example.invalid/v1","api":"anthropic-messages","apiKey":"test-key","models":[
			{"id":"unsupported","name":"Unsupported Model"}
		]}
	}}`, "")
	config, err := loadConfiguration(path)
	if err != nil {
		t.Fatal(err)
	}
	return config
}

func TestListGroupsByStatus(t *testing.T) {
	config := reportFixture(t)
	var out bytes.Buffer
	printList(&out, config.models, english, false)
	text := out.String()

	launchable := strings.Index(text, "Responses — launches directly (1)")
	probeable := strings.Index(text, "Completions — Ctrl+P probes Responses first (1)")
	unsupported := strings.Index(text, "Not launchable")
	if launchable < 0 || probeable < 0 || unsupported < 0 {
		t.Fatalf("missing group titles:\n%s", text)
	}
	if !(launchable < probeable && probeable < unsupported) {
		t.Errorf("groups are not ordered by launch eligibility:\n%s", text)
	}
	// The per-model status no longer repeats once per row; the group title
	// carries it, so the long status string appears at most once.
	if strings.Count(text, "Completions only until Responses is confirmed") != 0 {
		t.Errorf("probe status should not repeat per row:\n%s", text)
	}
	if !strings.Contains(text, "responses/launchable") || !strings.Contains(text, "Launchable Model") {
		t.Errorf("model id or name missing:\n%s", text)
	}
}

func TestListCollapsesAndExpands(t *testing.T) {
	config := reportFixture(t)
	var collapsed, expanded bytes.Buffer
	printList(&collapsed, config.models, english, false)
	printList(&expanded, config.models, english, true)

	if strings.Contains(collapsed.String(), "more · v lc list -all") {
		t.Errorf("three models per group should not collapse:\n%s", collapsed.String())
	}

	// Grow one group past the preview limit.
	var models []*ResolvedModel
	for _, m := range config.models {
		models = append(models, m)
		if m.ID.Model == "probeable" {
			for i := 0; i < listPreview+2; i++ {
				copy := *m
				copy.ID = modelID{m.ID.Provider, m.ID.Model + strings.Repeat("x", i+1)}
				models = append(models, &copy)
			}
		}
	}
	collapsed.Reset()
	expanded.Reset()
	printList(&collapsed, models, english, false)
	printList(&expanded, models, english, true)
	if !strings.Contains(collapsed.String(), "more · v lc list -all") {
		t.Errorf("collapsed list should advertise -all:\n%s", collapsed.String())
	}
	if strings.Contains(expanded.String(), "more · v lc list -all") {
		t.Errorf("-all should not collapse:\n%s", expanded.String())
	}
	if strings.Count(expanded.String(), "  ") < len(models) {
		t.Errorf("-all should print every model")
	}
}

func TestListStaysWithinWidth(t *testing.T) {
	config := reportFixture(t)
	var out bytes.Buffer
	printList(&out, config.models, english, true)
	for _, line := range strings.Split(out.String(), "\n") {
		if width := uniseg.StringWidth(line); width > outputWidth() {
			t.Errorf("line is %d columns wide: %q", width, line)
		}
	}
}

func TestDoctorCollapsesSharedRecords(t *testing.T) {
	config := reportFixture(t)
	var out bytes.Buffer
	printDoctor(&out, config, codexCLI{path: "/opt/codex", version: "0.174.0"}, nil, english)
	text := out.String()

	for _, want := range []string{
		`Pi models "`, "Native Codex \"/opt/codex\"", "Codex version 0.174.0",
		"E explicit · I inherited · B built-in",
		"credential models.json",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("doctor output missing %q:\n%s", want, text)
		}
	}
	// The three models differ only by protocol, so each needs its own record.
	if !strings.Contains(text, "completions/probeable") || !strings.Contains(text, "responses/launchable") {
		t.Errorf("doctor should list every model with its own record:\n%s", text)
	}
	// Provenance markers replace the old 17-field word dump.
	if strings.Contains(text, "api=inherited") || strings.Contains(text, "samplingParams=unresolved") {
		t.Errorf("doctor still prints resolved defaults:\n%s", text)
	}
	if !strings.Contains(text, "baseUrl=I") {
		t.Errorf("doctor should mark inherited fields:\n%s", text)
	}
}

func TestDoctorSharesIdenticalRecords(t *testing.T) {
	path := configFixture(t, `{"providers":{
		"proxy":{"baseUrl":"https://example.invalid/v1","api":"openai-responses","apiKey":"test-key","models":[
			{"id":"alpha","name":"Alpha","reasoning":true},
			{"id":"beta","name":"Beta","reasoning":true},
			{"id":"gamma","name":"Gamma","reasoning":true}
		]}
	}}`, "")
	config, err := loadConfiguration(path)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	printDoctor(&out, config, codexCLI{}, nil, english)
	text := out.String()

	if !strings.Contains(text, "3 models sharing this record") {
		t.Errorf("identical records should collapse into one block:\n%s", text)
	}
	for _, id := range []string{"proxy/alpha", "proxy/beta", "proxy/gamma"} {
		if !strings.Contains(text, id) {
			t.Errorf("collapsed record should still name %s:\n%s", id, text)
		}
	}
	// The shared field line is printed once, not once per model.
	if strings.Count(text, "reasoning=E") != 1 {
		t.Errorf("shared record repeated its fields:\n%s", text)
	}
}

func TestDoctorReportsCodexFailure(t *testing.T) {
	config := reportFixture(t)
	var out bytes.Buffer
	printDoctor(&out, config, codexCLI{}, errTestCodex{}, english)
	if !strings.Contains(out.String(), "codex is missing") {
		t.Errorf("doctor should surface the Codex error:\n%s", out.String())
	}
}

type errTestCodex struct{}

func (errTestCodex) Error() string { return "codex is missing" }

func TestCarriedFieldsSkipsResolvedDefaults(t *testing.T) {
	config := reportFixture(t)
	m := modelFixture(t, config, modelID{"responses", "launchable"})
	carried := strings.Join(carriedFields(m), " ")
	if strings.Contains(carried, "samplingParams") || strings.Contains(carried, "promptCache") {
		t.Errorf("unresolved defaults should not count as carried: %s", carried)
	}
	if !strings.Contains(carried, "api") || !strings.Contains(carried, "baseUrl") {
		t.Errorf("inherited provider fields should count as carried: %s", carried)
	}
}

func TestGroupByStatusKeepsCallerOrder(t *testing.T) {
	config := reportFixture(t)
	before := make([]modelID, len(config.models))
	for i, m := range config.models {
		before[i] = m.ID
	}
	groupByStatus(config.models, english)
	for i, m := range config.models {
		if m.ID != before[i] {
			t.Fatalf("grouping mutated the input order at %d", i)
		}
	}
}

func TestTruncateAndWrap(t *testing.T) {
	if got := truncate("协议兼容测试", 5); uniseg.StringWidth(got) > 5 {
		t.Errorf("truncate exceeded width: %q", got)
	}
	if got := truncate("short", 10); got != "short" {
		t.Errorf("truncate shortened a fitting string: %q", got)
	}
	lines := wrapIndented([]string{"aaaaaaaa", "bbbbbbbb", "cccccccc"}, "  ", 12)
	for _, line := range lines {
		if uniseg.StringWidth(line) > 12 {
			t.Errorf("wrapped line is too wide: %q", line)
		}
	}
	if len(lines) != 3 {
		t.Errorf("expected one token per line, got %q", lines)
	}
}
