package plugin_gcm

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestActionMenuCopy verifies that choosing "1" (or empty = default)
// routes to the copy path. Clipboard may fail in headless env, so
// we only check that it doesn't panic and produces some output.
func TestActionMenuCopy(t *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	input := "\n" // empty = default = copy
	r, w, _ := os.Pipe()
	w.Write([]byte(input))
	w.Close()
	os.Stdin = r

	g := &Gcm{}
	_ = g.actionMenu("feat: test message", "", "staged", false)
	// No error check: clipboard may fail in headless CI.
	// The test verifies the code path doesn't panic.
}

// TestActionMenuDoNothing verifies option 4 does nothing.
func TestActionMenuDoNothing(t *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	r, w, _ := os.Pipe()
	w.Write([]byte("4\n"))
	w.Close()
	os.Stdin = r

	g := &Gcm{}
	err := g.actionMenu("feat: test message", "", "staged", false)
	if err != nil {
		t.Fatalf("actionMenu returned error: %v", err)
	}
}

// TestActionMenuUnknown verifies unknown input doesn't crash.
func TestActionMenuUnknown(t *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	r, w, _ := os.Pipe()
	w.Write([]byte("xyz\n"))
	w.Close()
	os.Stdin = r

	g := &Gcm{}
	err := g.actionMenu("feat: test message", "", "staged", false)
	if err != nil {
		t.Fatalf("actionMenu returned error: %v", err)
	}
}

// TestActionMenuOutput verifies the menu text contains expected options.
func TestActionMenuOutput(t *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	// Capture stdout via pipe
	rIn, wIn, _ := os.Pipe()
	wIn.Write([]byte("4\n"))
	wIn.Close()
	os.Stdin = rIn

	rOut, wOut, _ := os.Pipe()
	oldStdout := os.Stdout
	os.Stdout = wOut
	defer func() { os.Stdout = oldStdout }()

	g := &Gcm{}
	_ = g.actionMenu("feat: test message", "", "staged", false)

	wOut.Close()
	out, _ := io.ReadAll(rOut)

	output := string(out)
	checks := []string{
		"What would you like to do?",
		"Copy to clipboard",
		"Commit with this message",
		"Commit and push",
		"Do nothing",
		"Choice [1-4]",
	}
	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("expected output to contain %q, got: %s", check, output)
		}
	}
}

// TestCondenseDiffSmall returns the diff unchanged when under the limit.
func TestCondenseDiffSmall(t *testing.T) {
	diff := "diff --git a/foo b/foo\nindex abc..def 100644\n--- a/foo\n+++ b/foo\n@@ -1,3 +1,3 @@\n old\n-old line\n+new line\n"
	got := condenseDiff(diff, 10000)
	if got != diff {
		t.Errorf("condenseDiff changed a small diff")
	}
}

// TestCondenseDiffLarge preserves all file headers when the diff is large.
func TestCondenseDiffLarge(t *testing.T) {
	var diff strings.Builder
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&diff, "diff --git a/file%d.go b/file%d.go\n", i, i)
		diff.WriteString("index abc..def 100644\n")
		diff.WriteString("--- a/file.go\n+++ b/file.go\n")
		fmt.Fprintf(&diff, "@@ -1,100 +1,100 @@\n")
		for j := 0; j < 100; j++ {
			fmt.Fprintf(&diff, "-old line %d\n", j)
			fmt.Fprintf(&diff, "+new line %d\n", j)
		}
	}

	got := condenseDiff(diff.String(), 2000)
	// Every file header must survive.
	for i := 0; i < 5; i++ {
		want := fmt.Sprintf("diff --git a/file%d.go", i)
		if !strings.Contains(got, want) {
			t.Errorf("condensed diff lost file header %q", want)
		}
	}
	// Must be under budget (or very close).
	if len(got) > 3000 {
		t.Errorf("condensed diff too large: %d chars", len(got))
	}
	// Should contain trim markers.
	if !strings.Contains(got, "more changes trimmed") {
		t.Errorf("condensed diff should contain trim markers")
	}
}

// TestCondenseDiffManyFiles keeps real changed lines when the per-file
// budget is too small for a proportional share.
func TestCondenseDiffManyFiles(t *testing.T) {
	var diff strings.Builder
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&diff, "diff --git a/file%d.go b/file%d.go\n", i, i)
		diff.WriteString("@@ -1,5 +1,5 @@\n-old\n+new\n")
	}

	got := condenseDiff(diff.String(), 500)
	// The change content must survive, not just headers.
	if !strings.Contains(got, "+new") {
		t.Errorf("condensed diff dropped every changed line: %s", got)
	}
	if !strings.Contains(got, "files changed") {
		t.Errorf("condensed diff should carry a stat summary")
	}
	if len(got) > 600 {
		t.Errorf("condensed diff too large: %d chars", len(got))
	}
}

// TestEstimateTokensCoversASCIIAndCJK guards the char-to-token heuristic.
func TestEstimateTokensCoversASCIIAndCJK(t *testing.T) {
	// ~3.5 ASCII chars per token.
	if got := estimateTokens(strings.Repeat("a", 350)); got < 95 || got > 110 {
		t.Errorf("estimateTokens(350 ascii) = %d, want ~100", got)
	}
	// CJK is charged more per rune.
	if got := estimateTokens(strings.Repeat("中", 100)); got < 140 {
		t.Errorf("estimateTokens(100 CJK) = %d, want >= 140", got)
	}
	if got := estimateTokens(""); got > 1 {
		t.Errorf("estimateTokens(empty) = %d, want <= 1", got)
	}
}

// TestFitDiffRespectsTokenBudget keeps the payload inside the budget even
// when the content mix (CJK, many files) makes the char estimate optimistic.
func TestFitDiffRespectsTokenBudget(t *testing.T) {
	big := strings.Repeat("中的文改\n", 20000)
	got := fitDiff(big, 3000)
	if est := estimateTokens(got); est > 3000 {
		t.Errorf("fitDiff produced %d tokens for a 3000 token budget", est)
	}
	small := "diff --git a/x b/x\n+one\n"
	if fitDiff(small, 3000) != small {
		t.Errorf("fitDiff altered a diff that already fits")
	}
}

// TestTruncateDiffKeepsRunesAndLines ensures the cut never splits a UTF-8
// rune or leaves half a line behind.
func TestTruncateDiffKeepsRunesAndLines(t *testing.T) {
	line := "中文内容一二三四五六七八九十\n"
	got := truncateDiff(strings.Repeat(line, 50), 100)
	body := strings.Split(got, "[diff truncated")[0]
	if !strings.HasPrefix(got, body) {
		t.Fatalf("unexpected truncation output: %q", got)
	}
	if !strings.HasSuffix(body, "\n") {
		t.Errorf("truncation did not land on a line boundary: %q", body)
	}
	if !utf8.ValidString(got) {
		t.Errorf("truncation split a UTF-8 rune: %q", got)
	}
	if len(body) > 100 {
		t.Errorf("truncated body is %d chars, want <= 100", len(body))
	}
}

// TestShrinkBudgetsShrinksInputThenGrowsOutput pins the truncation retry
// strategy: a bigger output reservation is useless while the diff still
// hogs the context window.
func TestShrinkBudgetsShrinksInputThenGrowsOutput(t *testing.T) {
	in, out := shrinkBudgets(12000, 800)
	if in >= 12000 || out != 800 {
		t.Errorf("shrinkBudgets(12000, 800) = (%d, %d), want input shrunk only", in, out)
	}
	in, out = shrinkBudgets(minInputTokens, 800)
	if in != minInputTokens || out <= 800 {
		t.Errorf("shrinkBudgets at the floor = (%d, %d), want output grown", in, out)
	}
}

// TestFitRequestKeepsPromptInBudget checks the whole prompt - stat, wrapper
// text and diff - against the input budget, not just the diff.
func TestFitRequestKeepsPromptInBudget(t *testing.T) {
	var stat strings.Builder
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&stat, " f%03d.go | 120 +++++++++++---------------------------\n", i)
	}
	req := genRequest{diff: bigDiff(400), stat: stat.String(), inputTokens: 4000}

	for _, budget := range []int{4000, 2000} {
		s, d := fitRequest(req, budget)
		if est := estimateTokens(buildUserPrompt(s, d)); est > budget {
			t.Errorf("prompt for a %d token budget came out at %d tokens", budget, est)
		}
		if strings.TrimSpace(d) == "" {
			t.Errorf("budget %d left no diff at all", budget)
		}
	}
}

// bigDiff builds a diff with files files, each with a few changed lines.
func bigDiff(files int) string {
	var b strings.Builder
	for i := 0; i < files; i++ {
		fmt.Fprintf(&b, "diff --git a/f%03d.go b/f%03d.go\n", i, i)
		b.WriteString("@@ -1,20 +1,20 @@\n")
		for j := 0; j < 20; j++ {
			fmt.Fprintf(&b, "-old line %d in file %d with padding text\n+new line %d in file %d with padding text\n", j, i, j, i)
		}
	}
	return b.String()
}

// TestGenerateRetriesTruncationWithSmallerDiff reproduces the reported bug:
// finish_reason "length" with empty content must be retried (not reported as
// a hard failure) and the retry must send a smaller diff.
func TestGenerateRetriesTruncationWithSmallerDiff(t *testing.T) {
	old := retryDelay
	retryDelay = 0
	defer func() { retryDelay = old }()

	var sizes []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &req); err != nil {
			t.Errorf("server could not decode request: %v", err)
		}
		sizes = append(sizes, len(req.Messages[len(req.Messages)-1].Content))
		if len(sizes) == 1 {
			fmt.Fprint(w, `{"choices":[{"message":{"content":""},"finish_reason":"length"}]}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"feat: ok"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()

	msg, err := generateWithRetry(genRequest{
		baseURL: srv.URL, apiKey: "k", model: "m",
		diff: bigDiff(400), inputTokens: 12000, outputTokens: 800,
	})
	if err != nil {
		t.Fatalf("generateWithRetry returned error: %v", err)
	}
	if msg != "feat: ok" {
		t.Errorf("msg = %q, want %q", msg, "feat: ok")
	}
	if len(sizes) != 2 {
		t.Fatalf("expected 2 attempts, got %d", len(sizes))
	}
	if sizes[1] >= sizes[0] {
		t.Errorf("retry sent %d chars, not smaller than the first attempt's %d", sizes[1], sizes[0])
	}
}

// TestGenerateReturnsPartialOnPersistentTruncation keeps whatever the model
// did emit when it keeps hitting the limit, instead of failing the run.
func TestGenerateReturnsPartialOnPersistentTruncation(t *testing.T) {
	old := retryDelay
	retryDelay = 0
	defer func() { retryDelay = old }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"feat: half a mes"},"finish_reason":"length"}]}`)
	}))
	defer srv.Close()

	msg, err := generateWithRetry(genRequest{
		baseURL: srv.URL, apiKey: "k", model: "m",
		diff: bigDiff(5), inputTokens: 4000, outputTokens: 800,
	})
	if err != nil {
		t.Fatalf("persistent truncation should return the partial message, got error: %v", err)
	}
	if msg != "feat: half a mes" {
		t.Errorf("msg = %q, want the partial content", msg)
	}
}

// TestGenerateContentFilterIsFatal makes sure a filtered reply is not retried.
func TestGenerateContentFilterIsFatal(t *testing.T) {
	old := retryDelay
	retryDelay = 0
	defer func() { retryDelay = old }()

	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{"choices":[{"message":{"content":""},"finish_reason":"content_filter"}]}`)
	}))
	defer srv.Close()

	_, err := generateWithRetry(genRequest{
		baseURL: srv.URL, apiKey: "k", model: "m",
		diff: bigDiff(2), inputTokens: 4000, outputTokens: 800,
	})
	if !errors.Is(err, errContentFiltered) {
		t.Fatalf("err = %v, want errContentFiltered", err)
	}
	if calls != 1 {
		t.Errorf("content_filter was retried %d times, want 1 attempt", calls)
	}
}

// TestDiffFileSummary builds a stat from pipe diff text.
func TestDiffFileSummary(t *testing.T) {
	diff := `diff --git a/foo.go b/foo.go
index abc..def 100644
--- a/foo.go
+++ b/foo.go
@@ -1,3 +1,3 @@
-old
+new
 context
diff --git a/bar.go b/bar.go
index abc..def 100644
--- a/bar.go
+++ b/bar.go
@@ -1,2 +1,4 @@
+added1
+added2
 context
-deleted
`
	stat := diffFileSummary(diff)
	if !strings.Contains(stat, "foo.go") {
		t.Errorf("stat missing foo.go")
	}
	if !strings.Contains(stat, "bar.go") {
		t.Errorf("stat missing bar.go")
	}
	if !strings.Contains(stat, "2 files changed") {
		t.Errorf("stat missing file count")
	}
	// foo.go: 1 added, 1 deleted; bar.go: 2 added, 1 deleted
	if !strings.Contains(stat, "3 insertions") {
		t.Errorf("stat missing total insertions")
	}
	if !strings.Contains(stat, "2 deletions") {
		t.Errorf("stat missing total deletions")
	}
}

// TestExtractFileName pulls file paths from diff headers.
func TestExtractFileName(t *testing.T) {
	cases := []struct {
		input, want string
	}{
		{"diff --git a/src/foo.go b/src/foo.go\n", "src/foo.go"},
		{"diff --git a/bar.txt b/bar.txt\n", "bar.txt"},
		{"no diff header here\n", ""},
	}
	for _, c := range cases {
		got := extractFileName(c.input)
		if got != c.want {
			t.Errorf("extractFileName(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

// TestCountChanges counts added/deleted lines.
func TestCountChanges(t *testing.T) {
	diff := `diff --git a/foo b/foo
--- a/foo
+++ b/foo
@@ -1,3 +1,3 @@
-old
+new
 context
-deleted
+added
`
	add, del := countChanges(diff)
	if add != 2 || del != 2 {
		t.Errorf("countChanges = (%d, %d), want (2, 2)", add, del)
	}
}
