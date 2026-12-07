package plugin_lcwpm

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/rivo/uniseg"
	"golang.org/x/term"
)

// listPreview is how many models each status group shows before collapsing.
const listPreview = 5

// statusGroup collects the models that share one picker status.
type statusGroup struct {
	status string
	models []*ResolvedModel
}

// groupByStatus buckets models in picker order: launchable first, then
// probeable, then everything else. A sorted copy keeps the caller's order
// intact while grouping equal statuses together.
func groupByStatus(models []*ResolvedModel, lang language) []statusGroup {
	sorted := slices.Clone(models)
	sortModels(sorted)
	var groups []statusGroup
	for _, m := range sorted {
		status := m.pickerStatus(lang)
		if len(groups) == 0 || groups[len(groups)-1].status != status {
			groups = append(groups, statusGroup{status: status})
		}
		groups[len(groups)-1].models = append(groups[len(groups)-1].models, m)
	}
	return groups
}

// groupTitle describes a group in one line, so the repeated per-model status
// does not have to be printed 426 times.
func (g statusGroup) title(lang language) string {
	count := fmt.Sprint(len(g.models))
	switch {
	case g.models[0].launchable():
		return lang.text("Responses — launches directly", "Responses — 可直接启动") + " (" + count + ")"
	case g.models[0].canProbe():
		return lang.text("Completions — Ctrl+P probes Responses first", "Completions — 需 Ctrl+P 探测 Responses") + " (" + count + ")"
	default:
		return lang.text("Not launchable — ", "") + g.status + " (" + count + ")"
	}
}

// modelRows renders one aligned "id  name" line per model, truncated to width.
func modelRows(w io.Writer, models []*ResolvedModel, width int, lang language) {
	idWidth := 0
	for _, m := range models {
		idWidth = max(idWidth, uniseg.StringWidth(safeText(m.ID.String())))
	}
	idWidth = min(idWidth, max(0, width/2))
	for _, m := range models {
		id := pad(safeText(m.ID.String()), idWidth)
		name := ""
		if m.Name.Value != "" && m.Name.Value != m.ID.Model {
			name = safeText(m.Name.Value)
		}
		line := "  " + id
		if name != "" {
			if room := width - uniseg.StringWidth(line) - 2; room >= 8 {
				line += "  " + truncate(name, room)
			}
		}
		fmt.Fprintln(w, strings.TrimRight(line, " "))
	}
}

// printList groups models by launch status and caps each group unless all is set.
func printList(w io.Writer, models []*ResolvedModel, lang language, all bool) {
	width := outputWidth()
	groups := groupByStatus(models, lang)
	for i, group := range groups {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, group.title(lang))
		shown := group.models
		if !all && len(shown) > listPreview {
			shown = shown[:listPreview]
		}
		modelRows(w, shown, width, lang)
		if hidden := len(group.models) - len(shown); hidden > 0 {
			fmt.Fprintf(w, "  %s\n", lang.text(
				fmt.Sprintf("… %d more · v lc list -all", hidden),
				fmt.Sprintf("… 另有 %d 个 · v lc list -all", hidden)))
		}
	}
}

// fieldLegend maps a resolved field onto its one-letter provenance marker.
func fieldLegend(origin source) string {
	switch origin {
	case explicit:
		return "E"
	case inherited:
		return "I"
	case builtin:
		return "B"
	default:
		return "·"
	}
}

// outputWidth returns the usable terminal width, defaulting to 80 when the
// output is redirected so piped output stays readable.
func outputWidth() int {
	if width, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && width > 0 {
		return min(width, 100)
	}
	return 80
}

// carriedFields lists the fields the user actually declared, so doctor shows
// what will carry over instead of 17 resolved defaults.
func carriedFields(m *ResolvedModel) []string {
	fields := []struct {
		name   string
		origin source
	}{
		{"api", m.API.Source}, {"baseUrl", m.BaseURL.Source}, {"name", m.Name.Source},
		{"reasoning", m.Reasoning.Source}, {"input", m.Input.Source},
		{"contextWindow", m.ContextWindow.Source}, {"maxTokens", m.MaxTokens.Source},
		{"cost", m.Cost.Source}, {"headers", m.Headers.Source}, {"compat", m.Compat.Source},
		{"authHeader", m.AuthHeader.Source}, {"thinkingLevelMap", m.ThinkingLevelMap.Source},
		{"samplingParams", m.SamplingParams.Source}, {"samplingParamsByThinkingLevel", m.SamplingByLevel.Source},
		{"promptCache", m.PromptCache.Source}, {"inputLimits", m.InputLimits.Source},
	}
	var carried []string
	for _, field := range fields {
		if userValue(field.origin) {
			carried = append(carried, field.name)
		}
	}
	return carried
}

// printDoctor prints the config header, one grouped table, then per-model
// details limited to declared fields plus the warnings that affect launching.
func printDoctor(w io.Writer, config *configuration, cli codexCLI, cliErr error, lang language) {
	width := outputWidth()
	fmt.Fprintf(w, lang.text("Pi models %q (%s, catalog %s)\nPi credentials %q\n",
		"Pi 模型配置 %q（%s，目录版本 %s）\nPi 凭证文件 %q\n"),
		config.path, config.pathSource, piVersion, config.authPath)
	if cli.path != "" {
		fmt.Fprintf(w, lang.text("Native Codex %q\n", "原生 Codex %q\n"), cli.path)
	}
	if cli.version != "" {
		fmt.Fprintf(w, lang.text("Codex version %s\n", "Codex 版本 %s\n"), cli.version)
	}
	if cliErr != nil {
		fmt.Fprintln(w, lang.diagnostic(cliErr.Error()))
	}
	if len(config.models) == 0 {
		fmt.Fprintln(w, lang.text("No models declared.", "没有已声明的模型。"))
		return
	}

	// The roster stays a summary here: `v lc list -all` prints every model, and
	// doctor's own value is the field provenance below.
	printList(w, config.models, lang, false)

	fmt.Fprintln(w)
	fmt.Fprintln(w, lang.text("E explicit · I inherited · B built-in · · default or unresolved",
		"E 显式 · I 继承 · B 内置 · · 默认或未解析"))
	carried := 0
	for _, m := range config.models {
		if len(carriedFields(m)) > 0 {
			carried++
		}
	}
	fmt.Fprintln(w, lang.text(
		fmt.Sprintf("%d of %d models declare their own fields; the rest use built-in Pi metadata.", carried, len(config.models)),
		fmt.Sprintf("%d/%d 个模型自带字段，其余使用 Pi 内置元数据。", carried, len(config.models))))

	// 415 of 534 models resolve entirely from the built-in catalog and carry no
	// per-model detail, so their block would only repeat what the legend says.
	var detailed []*ResolvedModel
	for _, m := range config.models {
		if len(carriedFields(m)) > 0 || len(m.warnings) > 0 {
			detailed = append(detailed, m)
		}
	}
	if omitted := len(config.models) - len(detailed); omitted > 0 {
		fmt.Fprintln(w, lang.text(
			fmt.Sprintf("%d models need no detail; the grouped list above is their whole record.", omitted),
			fmt.Sprintf("%d 个模型无需单独说明，上面的分组列表就是全部记录。", omitted)))
	}

	// Models that resolve the same way share one block: 119 detailed models
	// collapse to a handful of distinct records.
	type detailGroup struct {
		signature string
		lines     []string
		models    []*ResolvedModel
	}
	var records []*detailGroup
	bySignature := map[string]*detailGroup{}
	for _, m := range detailed {
		marked := make([]string, len(carriedFields(m)))
		for i, name := range carriedFields(m) {
			marked[i] = name + "=" + fieldLegend(sourceOf(m, name))
		}
		lines := wrapIndented(marked, "  ", width)
		if m.auth.label != "" {
			lines = append(lines, "  "+lang.text("credential ", "凭证来源 ")+m.auth.label)
		}
		for _, warning := range m.warnings {
			lines = append(lines, "  "+lang.diagnostic(warning))
		}
		signature := m.pickerStatus(lang) + "\n" + strings.Join(lines, "\n")
		group, ok := bySignature[signature]
		if !ok {
			group = &detailGroup{signature: signature, lines: lines}
			bySignature[signature] = group
			records = append(records, group)
		}
		group.models = append(group.models, m)
	}

	for _, record := range records {
		fmt.Fprintln(w)
		if len(record.models) == 1 {
			fmt.Fprintln(w, truncate(safeText(record.models[0].ID.String())+"  "+record.models[0].pickerStatus(lang), width))
		} else {
			fmt.Fprintf(w, lang.text("%d models sharing this record\n", "以下 %d 个模型配置相同\n"), len(record.models))
			// Short records read better as plain ids; long ones compress by provider.
			tokens := providerSummary(record.models)
			if len(record.models) <= 3 {
				tokens = make([]string, len(record.models))
				for i, m := range record.models {
					tokens[i] = safeText(m.ID.String())
				}
			}
			for _, line := range wrapIndented(tokens, "  ", width) {
				fmt.Fprintln(w, line)
			}
		}
		for _, line := range record.lines {
			fmt.Fprintln(w, line)
		}
	}
}

// providerSummary compresses a record's models into "provider (count)" tokens,
// keeping the full id when a provider contributes only one model.
func providerSummary(models []*ResolvedModel) []string {
	counts := map[string]int{}
	single := map[string]string{}
	var order []string
	for _, m := range models {
		provider := safeText(m.ID.Provider)
		if counts[provider] == 0 {
			order = append(order, provider)
		}
		counts[provider]++
		single[provider] = safeText(m.ID.String())
	}
	tokens := make([]string, len(order))
	for i, provider := range order {
		tokens[i] = fmt.Sprintf("%s (%d)", provider, counts[provider])
		if counts[provider] == 1 {
			tokens[i] = single[provider]
		}
	}
	return tokens
}

// sourceOf returns the provenance of a named field for the doctor legend.
func sourceOf(m *ResolvedModel, name string) source {
	switch name {
	case "api":
		return m.API.Source
	case "baseUrl":
		return m.BaseURL.Source
	case "name":
		return m.Name.Source
	case "reasoning":
		return m.Reasoning.Source
	case "input":
		return m.Input.Source
	case "contextWindow":
		return m.ContextWindow.Source
	case "maxTokens":
		return m.MaxTokens.Source
	case "cost":
		return m.Cost.Source
	case "headers":
		return m.Headers.Source
	case "compat":
		return m.Compat.Source
	case "authHeader":
		return m.AuthHeader.Source
	case "thinkingLevelMap":
		return m.ThinkingLevelMap.Source
	case "samplingParams":
		return m.SamplingParams.Source
	case "samplingParamsByThinkingLevel":
		return m.SamplingByLevel.Source
	case "promptCache":
		return m.PromptCache.Source
	case "inputLimits":
		return m.InputLimits.Source
	}
	return unresolved
}

// wrapIndented packs space-separated tokens into lines no wider than width.
func wrapIndented(tokens []string, indent string, width int) []string {
	var lines []string
	current := indent
	for _, token := range tokens {
		if uniseg.StringWidth(current) > len(indent) &&
			uniseg.StringWidth(current)+1+uniseg.StringWidth(token) > width {
			lines = append(lines, current)
			current = indent
		}
		if uniseg.StringWidth(current) > len(indent) {
			current += " "
		}
		current += token
	}
	if uniseg.StringWidth(current) > len(indent) {
		lines = append(lines, current)
	}
	return lines
}

// truncate shortens text to width columns, keeping the ellipsis inside it.
func truncate(text string, width int) string {
	if uniseg.StringWidth(text) <= width {
		return text
	}
	runes := []rune(text)
	for len(runes) > 0 && uniseg.StringWidth(string(runes)+"…") > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

// pad right-fills text with spaces to the given display width.
func pad(text string, width int) string {
	if missing := width - uniseg.StringWidth(text); missing > 0 {
		return text + strings.Repeat(" ", missing)
	}
	return text
}
