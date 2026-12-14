package plugin_gcm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/atotto/clipboard"
	"github.com/gookit/color"
	"github.com/gookit/ini/v2"
	"v/setting"
)

// The plugin talks to arbitrary OpenAI-compatible endpoints whose context
// windows range from 8k to 128k tokens, so both sides of the request are
// budgeted explicitly instead of trusting the provider to truncate sanely.
const (
	// defaultMaxInputTokens caps the diff sent to the model, in tokens.
	defaultMaxInputTokens = 12000
	// defaultMaxOutputTokens is the budget reserved for the commit message.
	// It is far more than the 1-3 lines actually needed on purpose: reasoning
	// models spend part of it on invisible tokens before emitting content, and
	// a tight budget ends as finish_reason "length" with empty content.
	defaultMaxOutputTokens = 800
	// minInputTokens is the floor a diff is shrunk to after a truncation
	// error. Below this the diff no longer carries a usable signal.
	minInputTokens = 2000
	// minFileBudget is the smallest per-file share worth trimming to; below it
	// the diff switches to a stat-plus-important-files layout.
	minFileBudget = 200
	// keepLinesPerHunk is how many added (and, separately, deleted) lines each
	// hunk keeps once a file is trimmed.
	keepLinesPerHunk = 4
	// promptOverheadTokens covers the system prompt plus the wrapper text that
	// buildUserPrompt adds around the stat and the diff.
	promptOverheadTokens = 200
)

// maxRetries is the number of extra attempts after the first one
// (network errors, empty responses, truncated responses).
const maxRetries = 2

// retryDelay is the pause between attempts; tests set it to 0.
var retryDelay = time.Second

// errTruncated marks a response the model could not finish within its output
// budget, usually because the input diff ate most of the context window.
var errTruncated = errors.New("response truncated by token limit (finish_reason: length)")

// errContentFiltered marks a reply blocked by the provider's safety filter.
var errContentFiltered = errors.New("content filtered by provider (finish_reason: content_filter)")

// noisePathspecs filters out lock files and generated bundles: on large
// changesets they dominate the token count while carrying no signal about
// what the commit actually does.
var noisePathspecs = []string{
	":(exclude)go.sum",
	":(exclude)**/*.lock",
	":(exclude)**/*lock.json",
	":(exclude)**/*lock.yaml",
	":(exclude)**/*.min.js",
	":(exclude)**/*.min.css",
	":(exclude)**/*.map",
	":(exclude)**/vendor/**",
	":(exclude)**/node_modules/**",
	":(exclude)**/dist/**",
}

const defaultBaseURL = "https://api.openai.com/v1"
const defaultModel = "gpt-4o-mini"

const systemPromptBase = `You are a commit message generator. Analyze the provided git diff and generate a concise commit message following Conventional Commits format.

Rules:
- Format: type(scope): description (scope optional)
- Types: feat, fix, refactor, docs, style, test, chore, perf, ci, build
- 1-3 lines max. Simple changes = 1 line only.
- No explanations, no signatures, no markdown.
- Describe WHAT changed, not WHY (the diff shows why).
- Output the commit message only, nothing else.`

// git diff sources
const (
	sourceStaged   = "staged"
	sourceUnstaged = "unstaged"
	sourceAll      = "all"
)

// Gencm is the plugin struct. The command is "gencm" (generate commit message).
// The struct keeps the old name "Gcm" for minimal churn in test files.
type Gcm struct {
	name        string
	version     string
	description string
	command     string
	args        map[string]string
	author      string
}

func (g *Gcm) Init() error {
	g.name = "gencm"
	g.version = "1.0.0"
	g.description = "Generate commit message from staged changes using AI"
	g.command = "gencm"
	g.args = map[string]string{
		"-add":     "Stage all changes (git add .) before generating",
		"-u":       "Use unstaged changes (git diff) instead of staged",
		"-a":       "Use all changes vs HEAD (git diff HEAD)",
		"-C":       "Run as if git was started in <path> (default: current directory)",
		"-lang":    "Commit message language: en, zh, or custom text",
		"-maxdiff": "Max diff size sent to the model, in estimated tokens",
		"-maxtok":  "Max output tokens reserved for the commit message",
		"-en":      "Generate in English (one-shot, does not change saved config)",
		"-zh":      "Generate in Chinese (one-shot, does not change saved config)",
		"-pipe":    "Read diff from stdin/pipe instead of running git (auto-detected)",
		"-copy":    "Copy the generated message to clipboard",
		"-h":       "Show help",
	}
	g.author = "vst"
	return nil
}

func (g *Gcm) GetName() string            { return g.name }
func (g *Gcm) GetVersion() string         { return g.version }
func (g *Gcm) GetDescription() string     { return g.description }
func (g *Gcm) GetCommand() string         { return g.command }
func (g *Gcm) GetArgs() map[string]string { return g.args }
func (g *Gcm) GetAuthor() string          { return g.author }
func (g *Gcm) GetAliases() []string       { return []string{"gc"} }
func (g *Gcm) Stop() error                { return nil }

func (g *Gcm) Run(args []string) error {
	var (
		stageAll bool
		wantPipe bool
		toClip   bool
		source   = sourceStaged
		pipeData string
		hasPipe  bool
		dir      string
		langFlag string
		diffFlag int // -maxdiff, in tokens
		outFlag  int // -maxtok, in tokens
	)

	// Parse args
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-add":
			stageAll = true
		case "-copy":
			toClip = true
		case "-u":
			source = sourceUnstaged
		case "-a":
			source = sourceAll
		case "-pipe":
			// main.go appends `-pipe <data>` when stdin is a pipe. A bare
			// -pipe means the user asked for pipe input but sent nothing.
			wantPipe = true
			if i+1 < len(args) {
				pipeData = args[i+1]
				hasPipe = true
				i++
			}
		case "-maxdiff":
			if i+1 < len(args) {
				diffFlag = positiveInt(args[i+1], diffFlag)
				i++
			}
		case "-maxtok":
			if i+1 < len(args) {
				outFlag = positiveInt(args[i+1], outFlag)
				i++
			}
		case "-h", "-help", "--help":
			g.printHelp()
			return nil
		case "-C":
			if i+1 < len(args) {
				dir = expandHome(args[i+1])
				i++
			}
		case "-en":
			langFlag = "en"
		case "-zh":
			langFlag = "zh"
		case "-lang":
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				langFlag = args[i+1]
				i++
			} else {
				// Bare -lang: show current setting and re-run setup.
				cur := ini.Default().String("gcm.lang", "")
				if cur == "" {
					cur = "en"
				}
				fmt.Printf("📦 Current language: %s\n", cur)
				fmt.Println()
				newLang := promptLangSetup()
				_ = newLang
				return nil
			}
		default:
			// A bare positional argument that is an existing directory is
			// treated as the git directory, so `v gencm ~/projects/app`
			// works as a shorthand for `v gencm -C ~/projects/app`.
			if !strings.HasPrefix(arg, "-") && dir == "" {
				if fi, err := os.Stat(expandHome(arg)); err == nil && fi.IsDir() {
					dir = expandHome(arg)
				}
			}
		}
	}

	// Resolve the commit message language.
	// Priority: -lang flag > settings.ini > default (en).
	lang := langFlag
	if lang == "" {
		lang = ini.Default().String("gcm.lang", "")
	}

	// First run in interactive mode: walk the user through language setup.
	if lang == "" && !hasPipe && !wantPipe {
		lang = promptLangSetup()
	}

	// Gather the diff
	var diff string
	var stat string
	switch {
	case hasPipe:
		diff = pipeData
		stat = diffFileSummary(diff)
	case wantPipe:
		return fmt.Errorf("no pipe input received. Use: git diff --cached | v gencm")
	default:
		// Check if we're in a git repository before running git commands
		if err := checkGitRepo(dir); err != nil {
			fmt.Print(notGitRepoMessage())
			return nil
		}
		if stageAll {
			if err := runGitAddAll(dir); err != nil {
				return err
			}
			fmt.Println("📦 Staged all changes (git add .)")
		}
		out, err := runGitDiff(dir, source, diffOptions{excludes: noisePathspecs})
		if err != nil {
			// Exclude-only pathspecs need git >= 1.9; fall back for old clients.
			out, err = runGitDiff(dir, source, diffOptions{})
		}
		if err != nil {
			return err
		}
		if strings.TrimSpace(out) == "" {
			// The exclusions can hide the only changes (a go.sum-only bump,
			// for example). Retry unfiltered before claiming there is nothing.
			if full, ferr := runGitDiff(dir, source, diffOptions{}); ferr == nil {
				out = full
			}
		}
		diff = out
		stat, _ = runGitDiffStat(dir, source)
	}

	if strings.TrimSpace(diff) == "" {
		fmt.Print(emptyDiffMessage(source, hasPipe))
		return nil
	}

	apiKey := ini.Default().String("gcm.api_key", "")
	if apiKey == "" {
		fmt.Print(missingKeyMessage())
		return nil
	}
	baseURL := ini.Default().String("gcm.base_url", defaultBaseURL)
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	model := ini.Default().String("gcm.model", defaultModel)
	if model == "" {
		model = defaultModel
	}

	inputTokens := diffFlag
	if inputTokens <= 0 {
		inputTokens = iniInt("gcm.max_input_tokens", defaultMaxInputTokens)
	}
	outputTokens := outFlag
	if outputTokens <= 0 {
		outputTokens = iniInt("gcm.max_output_tokens", defaultMaxOutputTokens)
	}

	// -U1 keeps one context line per hunk. It shaves 30-40% off a typical diff
	// with no loss of signal, so it runs before the more destructive per-file
	// condensing. Only possible when we own the git invocation (not on a pipe).
	if !hasPipe && estimateTokens(diff) > inputTokens {
		if tighter, terr := runGitDiff(dir, source, diffOptions{excludes: noisePathspecs, context: 1}); terr == nil && len(tighter) < len(diff) {
			diff = tighter
		}
	}
	if estimateTokens(diff) > inputTokens {
		fmt.Printf("📦 Large change set (%d chars ≈ %d tokens); condensing to ~%d tokens.\n", len(diff), estimateTokens(diff), inputTokens)
	}

	fmt.Printf("📦 Generating commit message (%s)...\n\n", model)

	message, err := generateWithRetry(genRequest{
		baseURL:      baseURL,
		apiKey:       apiKey,
		model:        model,
		lang:         lang,
		stat:         stat,
		diff:         diff,
		inputTokens:  inputTokens,
		outputTokens: outputTokens,
	})
	if err != nil {
		return err
	}
	if message == "" {
		return fmt.Errorf("the model returned an empty commit message after %d attempts", maxRetries)
	}

	fmt.Println(message)

	// Pipe mode: print only (optional -copy to copy), no interactive menu
	if hasPipe {
		if toClip {
			if err := clipboard.WriteAll(message); err != nil {
				return fmt.Errorf("failed to copy to clipboard: %w", err)
			}
			fmt.Println("\n✅ Copied to clipboard")
		}
		return nil
	}

	// Non-pipe mode: -copy shortcut skips the menu, just copy
	if toClip {
		if err := clipboard.WriteAll(message); err != nil {
			return fmt.Errorf("failed to copy to clipboard: %w", err)
		}
		fmt.Println("\n✅ Copied to clipboard")
		return nil
	}

	// Interactive action menu
	return g.actionMenu(message, dir, source, stageAll)
}

// actionMenu shows an interactive menu after generating a commit message.
func (g *Gcm) actionMenu(message, dir, source string, stageAll bool) error {
	fmt.Println("\n─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─")
	fmt.Println("📦 What would you like to do?")
	fmt.Println()
	fmt.Println("  1) Copy to clipboard (default)")
	fmt.Println("  2) Commit with this message")
	fmt.Println("  3) Commit and push")
	fmt.Println("  4) Do nothing")
	fmt.Println()
	fmt.Print("Choice [1-4]: ")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	choice := strings.TrimSpace(scanner.Text())

	if choice == "" {
		choice = "1"
	}

	switch choice {
	case "1", "":
		if err := clipboard.WriteAll(message); err != nil {
			return fmt.Errorf("failed to copy to clipboard: %w", err)
		}
		fmt.Println("✅ Copied to clipboard")
	case "2":
		if source == sourceUnstaged || source == sourceAll {
			if err := runGitAddAll(dir); err != nil {
				return err
			}
		}
		if err := gitCommit(message, dir); err != nil {
			return err
		}
		fmt.Println("✅ Committed")
	case "3":
		if source == sourceUnstaged || source == sourceAll {
			if err := runGitAddAll(dir); err != nil {
				return err
			}
		}
		if err := gitCommit(message, dir); err != nil {
			return err
		}
		fmt.Println("✅ Committed")
		if err := gitPush(dir); err != nil {
			return err
		}
		fmt.Println("✅ Pushed")
	case "4":
		fmt.Println("👌 Done, no action taken")
	default:
		fmt.Println("👌 Unknown choice, message printed above")
	}
	return nil
}

// gitCommit runs git commit with the given message.
func gitCommit(message, dir string) error {
	args := []string{"commit", "-m", message}
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git commit failed: %w", err)
	}
	return nil
}

// gitPush runs git push.
func gitPush(dir string) error {
	args := []string{"push"}
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git push failed: %w", err)
	}
	return nil
}

// checkGitRepo returns nil if the directory is inside a git repository.
func checkGitRepo(dir string) error {
	args := []string{"rev-parse", "--is-inside-work-tree"}
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	cmd := exec.Command("git", args...)
	cmd.Stderr = nil
	cmd.Stdout = nil
	return cmd.Run()
}

// positiveInt parses a positive integer argument, returning def on garbage.
func positiveInt(raw string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return def
	}
	return n
}

// iniInt reads a positive integer from settings, falling back to def.
func iniInt(key string, def int) int {
	return positiveInt(ini.Default().String(key, ""), def)
}

// expandHome replaces a leading ~ with the user's home directory.
func expandHome(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return home + path[1:]
}

// notGitRepoMessage returns a friendly message when not in a git repository.
func notGitRepoMessage() string {
	return "📦 Not a git repository. Run `git init` or navigate to a git project first.\n"
}

// diffOptions controls how a raw diff is collected.
type diffOptions struct {
	excludes []string // pathspec exclusions (lock files, bundles, ...)
	context  int      // unified context lines; 0 keeps git's default (3)
}

// diffArgs builds the git argv for a change source.
func diffArgs(source string, o diffOptions, stat bool) []string {
	var args []string
	switch source {
	case sourceUnstaged:
		args = []string{"diff"}
	case sourceAll:
		args = []string{"diff", "HEAD"}
	default:
		args = []string{"diff", "--cached"}
	}
	if stat {
		return append(args, "--stat")
	}
	if o.context > 0 {
		args = append(args, fmt.Sprintf("-U%d", o.context))
	}
	if len(o.excludes) > 0 {
		args = append(args, "--")
		args = append(args, o.excludes...)
	}
	return args
}

// runGitDiff shells out to git for the requested change source.
func runGitDiff(dir, source string, o diffOptions) (string, error) {
	gitArgs := diffArgs(source, o, false)
	if dir != "" {
		gitArgs = append([]string{"-C", dir}, gitArgs...)
	}

	cmd := exec.Command("git", gitArgs...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			return "", fmt.Errorf("failed to run git %s: %w: %s", strings.Join(gitArgs, " "), err, detail)
		}
		return "", fmt.Errorf("failed to run git %s: %w", strings.Join(gitArgs, " "), err)
	}
	return string(out), nil
}

// runGitDiffStat returns a compact file-level summary (git diff --stat).
// Failures are non-fatal; an empty string is returned.
func runGitDiffStat(dir, source string) (string, error) {
	gitArgs := diffArgs(source, diffOptions{}, true)
	if dir != "" {
		gitArgs = append([]string{"-C", dir}, gitArgs...)
	}

	cmd := exec.Command("git", gitArgs...)
	out, err := cmd.Output()
	if err != nil {
		return "", nil
	}
	return string(out), nil
}

// runGitAddAll stages all changes (git add .) so the subsequent
// git diff --cached captures everything.
func runGitAddAll(dir string) error {
	gitArgs := []string{"add", "."}
	if dir != "" {
		gitArgs = append([]string{"-C", dir}, gitArgs...)
	}
	cmd := exec.Command("git", gitArgs...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			return fmt.Errorf("failed to run git add .: %w: %s", err, detail)
		}
		return fmt.Errorf("failed to run git add .: %w", err)
	}
	return nil
}

// condenseDiff reduces a large diff to fit within maxChars while keeping
// file-level structure. Each file gets a proportional share of the budget;
// oversized files keep their headers plus a few changed lines per hunk.
// When there are too many files for a per-file share to mean anything, it
// switches to a full stat plus the most-changed files (see condenseByImportance).
func condenseDiff(diff string, maxChars int) string {
	if maxChars <= 0 || len(diff) <= maxChars {
		return diff
	}

	files := splitDiffFiles(diff)
	if len(files) == 0 {
		return truncateDiff(diff, maxChars)
	}

	// Give each file a proportional budget. Too many files means a budget so
	// small that headers alone would eat it without saying what changed.
	budget := maxChars / len(files)
	if budget < minFileBudget {
		return condenseByImportance(files, maxChars)
	}

	var result strings.Builder
	for _, f := range files {
		if len(f) <= budget {
			result.WriteString(f)
		} else {
			result.WriteString(trimFileDiff(f, budget))
		}
		result.WriteString("\n")
	}

	return truncateDiff(result.String(), maxChars)
}

// condenseByImportance handles changesets with more files than a proportional
// budget can serve. The complete stat is sent first so the model still sees
// the full scope, then the remaining budget goes to the files that changed
// most - far more informative than one header line per file.
func condenseByImportance(files []string, maxChars int) string {
	var b strings.Builder
	b.WriteString("[large change set: totals first, then the diffs of the most-changed files; ")
	b.WriteString("the full file list is in the stat above]\n")

	var add, del int
	for _, f := range files {
		a, d := countChanges(f)
		add += a
		del += d
	}
	b.WriteString(fmt.Sprintf(" %d files changed, %d insertions(+), %d deletions(-)\n\n", len(files), add, del))
	if b.Len() >= maxChars {
		return truncateDiff(b.String(), maxChars)
	}

	order := make([]int, len(files))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(x, y int) bool {
		return changedLines(files[order[x]]) > changedLines(files[order[y]])
	})

	for _, idx := range order {
		remaining := maxChars - b.Len()
		if remaining < minFileBudget {
			break
		}
		f := files[idx]
		if len(f) > remaining {
			f = trimFileDiff(f, remaining)
		}
		b.WriteString(f)
		if !strings.HasSuffix(f, "\n") {
			b.WriteString("\n")
		}
	}

	return truncateDiff(b.String(), maxChars)
}

// splitDiffFiles splits a unified diff into per-file sections.
func splitDiffFiles(diff string) []string {
	lines := strings.Split(diff, "\n")
	var files []string
	var cur strings.Builder
	started := false

	for _, line := range lines {
		if strings.HasPrefix(line, "diff --git ") {
			if started {
				files = append(files, cur.String())
				cur.Reset()
			}
			started = true
		}
		if started {
			cur.WriteString(line)
			cur.WriteString("\n")
		}
	}
	if cur.Len() > 0 {
		files = append(files, cur.String())
	}
	return files
}

// trimFileDiff keeps the file header and hunk headers, plus the first few
// changed lines (+/-) per hunk, trimming the rest to fit the budget. Adds and
// deletions are capped separately: a rewritten file puts every '-' line
// before its '+' lines, so a single shared cap would show only the deletions
// and hide what the new code actually is.
func trimFileDiff(fileDiff string, budget int) string {
	lines := strings.Split(fileDiff, "\n")
	var result strings.Builder
	var adds, dels int
	trimmed := false

	for _, line := range lines {
		// Always keep structural headers.
		if isDiffHeader(line) {
			flushTrimMarker(&result, &trimmed)
			result.WriteString(line)
			result.WriteString("\n")
			adds, dels = 0, 0
			continue
		}

		keep := false
		switch {
		case strings.HasPrefix(line, "+"):
			adds++
			keep = adds <= keepLinesPerHunk
		case strings.HasPrefix(line, "-"):
			dels++
			keep = dels <= keepLinesPerHunk
		}

		if keep {
			result.WriteString(line)
			result.WriteString("\n")
		} else if adds > keepLinesPerHunk || dels > keepLinesPerHunk {
			trimmed = true
		}

		if result.Len() >= budget {
			break
		}
	}
	flushTrimMarker(&result, &trimmed)

	return result.String()
}

// isDiffHeader reports whether a line is structural (file or hunk header).
func isDiffHeader(line string) bool {
	return strings.HasPrefix(line, "diff --git ") ||
		strings.HasPrefix(line, "index ") ||
		strings.HasPrefix(line, "--- ") ||
		strings.HasPrefix(line, "+++ ") ||
		strings.HasPrefix(line, "@@ ")
}

// flushTrimMarker writes the trim marker once per hunk, at its end, so the kept
// lines read as a contiguous snippet.
func flushTrimMarker(b *strings.Builder, trimmed *bool) {
	if *trimmed {
		b.WriteString("... [more changes trimmed]\n")
		*trimmed = false
	}
}

// diffFileSummary builds a compact --stat-like summary from a raw diff
// text, used when the diff comes from a pipe and git --stat is unavailable.
func diffFileSummary(diff string) string {
	files := splitDiffFiles(diff)
	if len(files) == 0 {
		return ""
	}

	var b strings.Builder
	var totalAdd, totalDel int
	for _, f := range files {
		name := extractFileName(f)
		if name == "" {
			continue
		}
		add, del := countChanges(f)
		totalAdd += add
		totalDel += del
		b.WriteString(fmt.Sprintf(" %4d +%-3d -%-3d %s\n", add+del, add, del, name))
	}
	b.WriteString(fmt.Sprintf(" %d files changed, %d insertions(+), %d deletions(-)\n",
		len(files), totalAdd, totalDel))
	return b.String()
}

// extractFileName pulls the file path from a "diff --git a/x b/x" line.
func extractFileName(fileDiff string) string {
	for _, line := range strings.Split(fileDiff, "\n") {
		if strings.HasPrefix(line, "diff --git a/") {
			rest := strings.TrimPrefix(line, "diff --git a/")
			if i := strings.Index(rest, " b/"); i >= 0 {
				return rest[:i]
			}
			return rest
		}
	}
	return ""
}

// countChanges returns (added, deleted) line counts for a single file diff.
func countChanges(fileDiff string) (int, int) {
	var add, del int
	for _, line := range strings.Split(fileDiff, "\n") {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			add++
		} else if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
			del++
		}
	}
	return add, del
}

// changedLines returns the total number of added+deleted lines.
func changedLines(fileDiff string) int {
	add, del := countChanges(fileDiff)
	return add + del
}

// estimateTokens approximates the tokenizer cost of s. Diffs are mostly ASCII
// (roughly 3.5 chars/token); anything above ASCII is charged 1.5 tokens per
// rune so CJK text (about 1-1.5 tokens per character) stays covered.
func estimateTokens(s string) int {
	var ascii, wide int
	for _, r := range s {
		if r < 0x80 {
			ascii++
		} else {
			wide++
		}
	}
	return ascii*2/7 + wide*3/2 + 1
}

// fitDiff condenses diff until its estimated token count fits budgetTokens.
// Characters and tokens do not convert at a fixed rate (code versus CJK text),
// so the character budget is bisected instead of guessed: the largest char
// budget whose condensed output still fits the token budget wins, which keeps
// the payload as informative as the budget allows.
func fitDiff(diff string, budgetTokens int) string {
	if budgetTokens <= 0 {
		budgetTokens = defaultMaxInputTokens
	}
	if estimateTokens(diff) <= budgetTokens {
		return diff
	}

	lo, hi := 1, budgetTokens*7/2
	if hi > len(diff) {
		hi = len(diff)
	}

	best := ""
	for i := 0; i < 12 && lo <= hi; i++ {
		mid := (lo + hi) / 2
		out := condenseDiff(diff, mid)
		if estimateTokens(out) <= budgetTokens {
			best = out
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if best == "" {
		return condenseDiff(diff, minFileBudget*2)
	}
	return best
}

// truncateDiff keeps the payload under maxChars, appending a note when cut.
// The cut lands on a line boundary and never splits a UTF-8 rune.
func truncateDiff(diff string, maxChars int) string {
	return truncateText(diff, maxChars, "diff")
}

// truncateText is truncateDiff with a caller-supplied label for the note.
func truncateText(text string, maxChars int, what string) string {
	if maxChars <= 0 || len(text) <= maxChars {
		return text
	}
	cut := maxChars
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	if i := strings.LastIndexByte(text[:cut], '\n'); i > 0 {
		cut = i + 1
	}
	var b strings.Builder
	b.WriteString(text[:cut])
	b.WriteString("[")
	b.WriteString(what)
	b.WriteString(" truncated: showing the first ")
	b.WriteString(fmt.Sprintf("%d of %d", cut, len(text)))
	b.WriteString(" characters]\n")
	return b.String()
}

// fitStat caps the file-level overview at about a sixth of the input budget.
// A changeset with thousands of files produces a stat that could otherwise
// crowd out the changes themselves.
func fitStat(stat string, budgetTokens int) string {
	if budgetTokens <= 0 {
		budgetTokens = defaultMaxInputTokens
	}
	limit := budgetTokens * 7 / 2 / 6
	if limit < 400 {
		limit = 400
	}
	return truncateText(stat, limit, "stat")
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
}

type chatResponse struct {
	Choices []struct {
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

// buildSystemPrompt returns the base prompt with a language directive appended.
// lang values: "en" or "" (English, default), "zh" (Chinese),
// or any other string treated as a custom instruction.
func buildSystemPrompt(lang string) string {
	switch lang {
	case "", "en":
		return systemPromptBase
	case "zh":
		return systemPromptBase + "\n- Write the commit message in Chinese."
	default:
		return systemPromptBase + "\n- " + lang
	}
}

// buildUserPrompt wraps the diff in a clear instruction. The stat gives
// the model a file-level overview; the diff provides the actual changes.
func buildUserPrompt(stat, diff string) string {
	var b strings.Builder
	b.WriteString("Generate a commit message for the following git diff. ")
	b.WriteString("Output ONLY the commit message, no explanation.\n\n")
	if strings.TrimSpace(stat) != "" {
		b.WriteString("---FILE CHANGES (git diff --stat)---\n")
		b.WriteString(stat)
		b.WriteString("---END FILE CHANGES---\n\n")
	}
	b.WriteString("---GIT DIFF---\n")
	b.WriteString(diff)
	b.WriteString("\n---END GIT DIFF---")
	return b.String()
}

// genRequest carries everything one generation run needs.
type genRequest struct {
	baseURL      string
	apiKey       string
	model        string
	lang         string
	stat         string
	diff         string
	inputTokens  int
	outputTokens int
}

// generateWithRetry calls the API up to maxRetries+1 times. Transient
// failures are retried as-is, but a truncated response is retried with a
// smaller diff and a larger output budget: resending the same oversized
// payload reproduces the same truncation.
func generateWithRetry(req genRequest) (string, error) {
	sysPrompt := buildSystemPrompt(req.lang)

	budget := req.inputTokens
	if budget <= 0 {
		budget = defaultMaxInputTokens
	}
	outTokens := req.outputTokens
	if outTokens <= 0 {
		outTokens = defaultMaxOutputTokens
	}

	var (
		lastErr     error
		bestPartial string
	)

	for attempt := 1; attempt <= maxRetries+1; attempt++ {
		if attempt > 1 {
			fmt.Printf("⏳ Retry %d/%d...\n", attempt-1, maxRetries)
			time.Sleep(retryDelay)
		}

		// Build the prompt for the current budget: the stat and the diff compete
		// for the same window, and the instruction text is never negotiable.
		stat, diff := fitRequest(req, budget)
		userMsg := buildUserPrompt(stat, diff)
		msg, truncated, err := generate(req.baseURL, req.apiKey, req.model, sysPrompt, userMsg, outTokens)

		switch {
		case err == nil && msg != "" && !truncated:
			return msg, nil

		case err != nil && isFatalError(err):
			return "", err

		case truncated:
			// Keep whatever the model managed to emit, but keep trying for a
			// complete message by making the next request cheaper on input and
			// more generous on output.
			if msg != "" && bestPartial == "" {
				bestPartial = msg
			}
			lastErr = fmt.Errorf("%w: the model's context is too small for this change set (prompt ≈ %d tokens, %d files)",
				errTruncated, estimateTokens(userMsg), len(splitDiffFiles(diff)))
			budget, outTokens = shrinkBudgets(budget, outTokens)

		case err != nil:
			lastErr = err

		default:
			lastErr = fmt.Errorf("empty response from model (attempt %d/%d)", attempt, maxRetries+1)
		}
	}

	if bestPartial != "" {
		fmt.Println("⚠ The model hit its output limit; the message below may be cut off.")
		fmt.Println("  Try a bigger model, or lower [gcm] max_input_tokens / raise max_output_tokens.")
		return bestPartial, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("unknown error after %d attempts", maxRetries+1)
	}
	return "", lastErr
}

// fitRequest splits a token budget between the stat overview and the diff,
// leaving room for the system prompt and the instructions around them.
func fitRequest(req genRequest, budget int) (stat, diff string) {
	stat = fitStat(req.stat, budget)
	remaining := budget - estimateTokens(buildUserPrompt(stat, "")) - promptOverheadTokens

	// Never squeeze the diff below a third of the budget (capped by the usual
	// floor): a prompt made only of file names tells the model nothing.
	diffShare := budget / 3
	if diffShare > minInputTokens {
		diffShare = minInputTokens
	}
	if remaining < diffShare {
		remaining = diffShare
	}
	return stat, fitDiff(req.diff, remaining)
}

// shrinkBudgets makes the next attempt cheaper on input and, once the diff is
// as small as it can usefully get, more generous on output - the only
// combination that resolves finish_reason "length".
func shrinkBudgets(input, output int) (int, int) {
	if input > minInputTokens {
		input = input * 2 / 3
		if input < minInputTokens {
			input = minInputTokens
		}
		return input, output
	}
	if output < 4096 {
		output *= 2
	}
	return input, output
}

// isFatalError returns true for errors that retrying cannot fix.
func isFatalError(err error) bool {
	return isAuthError(err) || errors.Is(err, errContentFiltered)
}

// isAuthError returns true if the error looks like an API key problem.
func isAuthError(err error) bool {
	s := err.Error()
	return strings.Contains(s, "401") ||
		strings.Contains(s, "403") ||
		strings.Contains(s, "unauthorized") ||
		strings.Contains(s, "forbidden") ||
		strings.Contains(s, "invalid_api_key") ||
		strings.Contains(s, "invalid api key")
}

// generate posts the diff to an OpenAI-compatible chat completions endpoint.
// The returned bool reports whether the model ran out of output budget
// (finish_reason "length"), which can happen with empty or partial content.
func generate(baseURL, apiKey, model, sysPrompt, userMsg string, maxTokens int) (string, bool, error) {
	if maxTokens <= 0 {
		maxTokens = defaultMaxOutputTokens
	}
	payload := chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userMsg},
		},
		MaxTokens:   maxTokens,
		Temperature: 0.3,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", false, fmt.Errorf("failed to encode request: %w", err)
	}

	endpoint := strings.TrimSuffix(baseURL, "/") + "/chat/completions"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", false, fmt.Errorf("failed to build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", false, fmt.Errorf("failed to call %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	var parsed chatResponse
	raw, err := readAll(resp)
	if err != nil {
		return "", false, err
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", false, fmt.Errorf("failed to decode response (HTTP %d): %w: %s", resp.StatusCode, err, truncateForError(string(raw)))
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", false, fmt.Errorf("api error (HTTP %d): %s", resp.StatusCode, parsed.Error.Message)
	}
	if resp.StatusCode != http.StatusOK {
		return "", false, fmt.Errorf("api returned HTTP %d: %s", resp.StatusCode, truncateForError(string(raw)))
	}
	if len(parsed.Choices) == 0 {
		return "", false, fmt.Errorf("api returned no choices: %s", truncateForError(string(raw)))
	}

	choice := parsed.Choices[0]
	msg := strings.TrimSpace(choice.Message.Content)

	// A truncated reply is reported for both the empty and the partial case:
	// committing half a sentence is worse than being told the request failed.
	switch choice.FinishReason {
	case "content_filter":
		return "", false, errContentFiltered
	case "length":
		return msg, true, nil
	}

	return msg, false, nil
}

func readAll(resp *http.Response) ([]byte, error) {
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	return buf.Bytes(), nil
}

// truncateForError keeps error output readable when a provider returns HTML or a large body.
func truncateForError(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 300 {
		return s
	}
	return s[:300] + "..."
}

func emptyDiffMessage(source string, fromPipe bool) string {
	var b strings.Builder
	if fromPipe {
		b.WriteString("📦 The piped diff is empty, nothing to describe.\n")
		return b.String()
	}

	switch source {
	case sourceUnstaged:
		b.WriteString("📦 No unstaged changes found.\n\n")
		b.WriteString("Your working tree is clean, or everything is already staged:\n")
		b.WriteString("  v gencm       Use staged changes (git diff --cached)\n")
		b.WriteString("  v gencm -a    Use all changes vs HEAD (git diff HEAD)\n")
	case sourceAll:
		b.WriteString("📦 No changes found against HEAD.\n\n")
		b.WriteString("Edit some files first, then run v gencm again.\n")
	default:
		b.WriteString("📦 No staged changes found.\n\n")
		b.WriteString("You have unstaged changes - pick one:\n")
		b.WriteString("  v gencm -add    Stage all then generate (git add .)\n")
		b.WriteString("  v gencm -u      Use unstaged changes (git diff)\n")
		b.WriteString("  v gencm -a      Use all changes vs HEAD (git diff HEAD)\n")
	}
	return b.String()
}

func missingKeyMessage() string {
	var b strings.Builder
	b.WriteString("🔑 No API key configured for gencm.\n\n")
	b.WriteString("Add a [gcm] section to ~/.v_tools/settings.ini:\n\n")
	b.WriteString("[gcm]\n")
	b.WriteString("api_key = sk-xxx\n")
	b.WriteString("base_url = https://api.openai.com/v1\n")
	b.WriteString("model = gpt-4o-mini\n\n")
	b.WriteString("⚙ base_url and model are optional; they default to the values above.\n")
	b.WriteString(fmt.Sprintf("⚙ max_input_tokens (%d) / max_output_tokens (%d) are optional tuning knobs.\n",
		defaultMaxInputTokens, defaultMaxOutputTokens))
	return b.String()
}

// promptLangSetup asks the user to pick a commit message language and
// saves the choice to settings.ini so it persists across runs.
// Returns the resolved lang value ("en", "zh", or a custom string).
func promptLangSetup() string {
	cur := ini.Default().String("gcm.lang", "")
	if cur == "" {
		cur = "en"
	}
	fmt.Printf("📦 Commit message language (current: %s)\n", cur)
	fmt.Println()
	fmt.Println("  1) English")
	fmt.Println("  2) 中文")
	fmt.Println("  3) Custom - describe in your own words")
	fmt.Println()
	fmt.Print("Choice [1-3]: ")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	choice := strings.TrimSpace(scanner.Text())

	var lang string
	switch choice {
	case "2":
		lang = "zh"
	case "3":
		fmt.Println("Describe the language/style (e.g. 'Write in Japanese', 'Write in Spanish, formal tone'):")
		fmt.Print("> ")
		scanner.Scan()
		custom := strings.TrimSpace(scanner.Text())
		if custom == "" {
			lang = "en"
		} else {
			lang = custom
		}
	default:
		lang = "en"
	}

	if err := setting.Set("lang", lang, "gcm"); err != nil {
		fmt.Printf("⚠ Failed to save language setting: %v\n", err)
	} else {
		fmt.Printf("✅ Language saved: %s\n\n", lang)
	}
	return lang
}

func (g *Gcm) printHelp() {
	color.Println("<gray>--------------------------------------------------</>")
	color.Printf("<fg=cyan;op=bold>gencm - Generate Commit Message v%s</>\n\n", g.version)
	color.Println("<fg=magenta;op=bold>Usage:</>")
	color.Println("  v gencm                       Generate from staged changes (default)")
	color.Println("  v gencm <green>-add</>                  Stage all (git add .) then generate")
	color.Println("  v gencm <green>-u</> / <green>-a</>                Unstaged / all-vs-HEAD changes")
	color.Println("  v gencm <green>-C</> ~/projects/myapp        Run in a specific git directory")
	color.Println("  git diff --cached | v gencm   Generate from piped diff")
	color.Println()
	color.Println("<fg=magenta;op=bold>Options:</>")
	color.Println("  <green>-add</>   Stage all changes (git add .) before generating")
	color.Println("  <green>-u</>     Use unstaged changes (git diff)")
	color.Println("  <green>-a</>     Use all changes vs HEAD (git diff HEAD)")
	color.Println("  <green>-C</>     <path>  Run as if git was started in <path> (default: cwd)")
	color.Println("  <green>-lang</>   Message language: en, zh, or custom text (default: en)")
	color.Println("  <green>-maxdiff</> <n> Diff budget sent to the model, in tokens (default: %d)", defaultMaxInputTokens)
	color.Println("  <green>-maxtok</>  <n> Output budget for the message, in tokens (default: %d)", defaultMaxOutputTokens)
	color.Println("  <green>-en</>    Generate in English (one-shot, does not save config)")
	color.Println("  <green>-zh</>    Generate in Chinese (one-shot, does not save config)")
	color.Println()
	color.Println("<gray>I/O: -pipe (auto) · -copy (skip menu) · -h</>")
	color.Println()
	color.Println("<gray>Short command: gc</>")
	color.Println("<gray>Interactive menu (non-pipe): 1) Copy  2) Commit  3) Commit+Push  4) Nothing</>")
	color.Printf("<gray>Large diffs are condensed to ≈%d input tokens: lock files and bundles are skipped, context lines dropped first.</>\n", defaultMaxInputTokens)
	color.Println("<gray>A truncated reply is retried with a smaller diff; tune with -maxdiff/-maxtok or [gcm] max_input_tokens/max_output_tokens.</>")
	color.Println("<gray>--------------------------------------------------</>")
}
