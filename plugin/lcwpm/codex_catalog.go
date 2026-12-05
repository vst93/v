package plugin_lcwpm

// Reasoning levels from codex debug models --bundled on Codex 0.174.0.
var nativeReasoningLevels = map[string][]string{
	"gpt-6.2-sol":              {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-6.2-astra":            {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-6-astra":              {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-6.1-sol":              {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-6.1-terra":            {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-6-sol":                {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-6-luna":               {"low", "medium", "high", "xhigh", "max"},
	"gpt-5.6-sol":              {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-5.6-terra":            {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-5.6-luna":             {"low", "medium", "high", "xhigh", "max"},
	"gpt-daybreak-blue-latest": {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-daybreak-red-latest":  {"low", "medium", "high", "xhigh", "max", "ultra"},
	"gpt-5.5":                  {"low", "medium", "high", "xhigh"},
	"codex-auto-review":        {"low", "medium", "high", "xhigh", "max"},
}
