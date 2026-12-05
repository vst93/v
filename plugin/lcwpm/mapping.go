package plugin_lcwpm

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const validatedCodex = "0.174.0"

type codexCapabilities struct {
	wireAPI       string
	contextWindow bool
}

var verifiedVersions = map[string]codexCapabilities{
	validatedCodex: {wireAPI: "responses", contextWindow: true},
}

func checkMapping(m *ResolvedModel) {
	if m.API.Value == "" || m.BaseURL.Value == "" {
		return
	}
	for _, option := range []struct {
		key   string
		value field[RawModel]
	}{
		{"samplingParams", m.SamplingParams},
		{"samplingParamsByThinkingLevel", m.SamplingByLevel},
		{"inputLimits", m.InputLimits},
	} {
		if userValue(option.value.Source) && len(option.value.Value) != 0 {
			m.warnings = append(m.warnings, option.key+" has no equivalent in Codex")
		}
	}
	if userValue(m.PromptCache.Source) && len(m.PromptCache.Value) > 0 {
		m.warnings = append(m.warnings, "Codex controls prompt cache retention")
	}
	if userValue(m.MaxTokens.Source) {
		m.warnings = append(m.warnings, "Codex controls the output token limit")
	}
	if userValue(m.Reasoning.Source) || userValue(m.ThinkingLevelMap.Source) {
		m.warnings = append(m.warnings, "Codex controls reasoning and effort")
	}
	if userValue(m.Compat.Source) && (m.API.Value == "openai-responses" || m.API.Value == "azure-openai-responses") {
		for _, key := range []string{"supportsDeveloperRole", "supportsMaxOutputTokens", "supportsStrictMode", "supportsLongCacheRetention", "promptCacheKeyMode"} {
			value := string(m.Compat.Value[key])
			if value == "false" || (key == "promptCacheKeyMode" && value == `"disabled"`) {
				m.warnings = append(m.warnings, "compat."+key+" may differ from Codex Responses behavior")
			}
		}
	}
}

func userValue(s source) bool { return s == explicit || s == inherited }

func (m *ResolvedModel) launchable() bool {
	return len(m.issues) == 0 && (m.API.Value == "openai-responses" || m.API.Value == "azure-openai-responses" || m.probe == probePassed)
}

func (m *ResolvedModel) canProbe() bool {
	return len(m.issues) == 0 && m.API.Value == "openai-completions"
}

func statusRank(m *ResolvedModel) int {
	if m.launchable() {
		return 0
	}
	if m.canProbe() {
		return 1
	}
	return 2
}

func (m *ResolvedModel) status() string {
	return m.pickerStatus(english)
}

type launchPlan struct {
	args []string
	env  []string
}

type thinkingChoice struct{ level, effort string }

func thinkingChoices(m *ResolvedModel) []thinkingChoice {
	choices := []thinkingChoice{{}}
	if !m.Reasoning.Value || (m.API.Value != "openai-responses" && m.API.Value != "azure-openai-responses") {
		return choices
	}
	accepted, known := nativeReasoningLevels[m.ID.Model]
	if !known {
		accepted = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}
	}
	for _, level := range thinkingLevels {
		// Pi Responses maps off to none, uses the other basic levels as
		// written, and requires xhigh and max to be explicitly enabled.
		effort := level
		if mapped, exists := m.ThinkingLevelMap.Value[level]; exists {
			if mapped == nil {
				continue
			}
			effort = *mapped
		} else {
			switch level {
			case "off":
				effort = "none"
			case "xhigh", "max":
				continue
			}
		}
		if slices.Contains(accepted, effort) {
			choices = append(choices, thinkingChoice{level, effort})
		}
	}
	return choices
}

func mappedThinking(m *ResolvedModel, level string) (string, string) {
	for _, choice := range thinkingChoices(m) {
		if choice.level == level {
			return choice.effort, ""
		}
	}
	return "", "No equivalent thinking level in Codex. Using its configured effort"
}

func buildLaunch(m *ResolvedModel, caps codexCapabilities, passthrough []string, effort string) (launchPlan, error) {
	if !m.launchable() {
		return launchPlan{}, fmt.Errorf("%s: %s", m.ID, m.status())
	}
	if caps.wireAPI == "" {
		return launchPlan{}, fmt.Errorf("Codex protocol capabilities are unverified")
	}
	if err := validatePassthrough(passthrough); err != nil {
		return launchPlan{}, err
	}
	hash := sha256.Sum256([]byte(m.ID.Provider))
	providerID := fmt.Sprintf("lcwpm_%x", hash[:12])
	prefix := strings.ToUpper(providerID) + "_"
	provider := map[string]any{
		"name":                 providerID,
		"base_url":             m.BaseURL.Value,
		"wire_api":             caps.wireAPI,
		"requires_openai_auth": false,
		"supports_websockets":  false,
	}
	env := make(map[string]string)
	if m.auth.bearer != "" {
		provider["env_key"] = prefix + "KEY"
		env[prefix+"KEY"] = m.auth.bearer
	}
	headers := make(map[string]string)
	for index, name := range slices.Sorted(maps.Keys(m.auth.headers)) {
		envName := fmt.Sprintf("%sHEADER_%d", prefix, index)
		headers[name] = envName
		env[envName] = m.auth.headers[name]
	}
	if len(headers) > 0 {
		provider["env_http_headers"] = headers
	}
	if m.azureAPIVersion != "" {
		provider["query_params"] = map[string]string{"api-version": m.azureAPIVersion}
	}

	// Override the entire provider table. Dotted field overrides could leave
	// credentials or routing from a persistent provider with the same ID.
	values := []struct {
		key   string
		value any
	}{
		{"model_provider", providerID},
		{"model_providers." + providerID, provider},
	}
	if caps.contextWindow && (m.ContextWindow.Source != defaulted || !nativeModel(m.ID.Model)) {
		values = append(values, struct {
			key   string
			value any
		}{"model_context_window", m.ContextWindow.Value})
	}
	if effort != "" {
		values = append(values, struct {
			key   string
			value any
		}{"model_reasoning_effort", effort})
	}

	args := []string{"codex", "--model=" + m.ID.Model}
	for _, value := range values {
		override, err := tomlOverride(value.key, value.value)
		if err != nil {
			return launchPlan{}, err
		}
		args = append(args, "-c", override)
	}
	endFlags := slices.Index(passthrough, "--")
	if endFlags < 0 {
		endFlags = len(passthrough)
	}
	if !slices.Contains(passthrough[:endFlags], "--no-daemon") {
		// An existing Codex daemon cannot read this process's credential env.
		args = append(args, "--no-daemon")
	}
	return launchPlan{append(args, passthrough...), launchEnvironment(env)}, nil
}

func tomlOverride(key string, value any) (string, error) {
	var encoded bytes.Buffer
	// The encoder emits inline tables for maps nested in an array. Unwrap
	// the single element to also support quoting and escaping nested keys.
	if err := toml.NewEncoder(&encoded).Encode(map[string]any{"value": []any{false, value}}); err != nil {
		return "", fmt.Errorf("serialize Codex config: %w", err)
	}
	result, ok := strings.CutPrefix(strings.TrimSpace(encoded.String()), "value = [false, ")
	if !ok || !strings.HasSuffix(result, "]") {
		return "", fmt.Errorf("unexpected serialized Codex config")
	}
	return key + "=" + strings.TrimSuffix(result, "]"), nil
}

func nativeModel(id string) bool {
	_, ok := nativeReasoningLevels[id]
	return ok
}

func launchEnvironment(add map[string]string) []string {
	var result []string
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(name, "LCWPM_") {
			result = append(result, entry)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(add)) {
		result = append(result, name+"="+add[name])
	}
	return result
}

func validatePassthrough(args []string) error {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			// Clap consumes the rest as positional input at this level.
			break
		}
		key, value, hasValue := strings.Cut(arg, "=")
		switch key {
		case "--model", "--oss", "--local-provider", "--remote", "--remote-auth-token-env", "--cloud", "--env":
			return fmt.Errorf("Codex argument %s conflicts with the selected provider or model", key)
		case "--config":
			if !hasValue {
				i++
				if i < len(args) {
					value = args[i]
				}
			}
			if err := validateOverride(value); err != nil {
				return err
			}
		default:
			if !strings.HasPrefix(key, "-") || strings.HasPrefix(key, "--") {
				continue
			}
			for index, option := range arg[1:] {
				switch option {
				case 'm':
					return fmt.Errorf("Codex argument -m conflicts with the selected model")
				case 'c':
					value := strings.TrimPrefix(arg[index+2:], "=")
					if value == "" {
						i++
						if i < len(args) {
							value = args[i]
						}
					}
					if err := validateOverride(value); err != nil {
						return err
					}
				}
				if strings.ContainsRune("mciapsCo", option) {
					break
				}
			}
		}
	}
	return nil
}

func validateOverride(override string) error {
	key, _, ok := strings.Cut(override, "=")
	if !ok || strings.TrimSpace(key) == "" {
		return fmt.Errorf("invalid Codex config override")
	}
	// Codex paths are dotted. Reject quoted and compound spellings to keep
	// auth, routing and model selection invariant across config layers.
	root := strings.TrimSpace(strings.SplitN(key, ".", 2)[0])
	if !safeConfigKey(root) {
		return fmt.Errorf("invalid Codex config key")
	}
	switch {
	case root == "model", root == "oss_provider", root == "openai_base_url", root == "openai_websocket_base_url",
		root == "profile", root == "profiles", root == "codex_home", strings.EqualFold(root, "CODEX_HOME"),
		root == "forced_login_method", root == "forced_chatgpt_workspace_id", root == "cli_auth_credentials_store",
		root == "chatgpt_base_url", root == "api_key", root == "auth", strings.HasPrefix(root, "model_provider"):
		return fmt.Errorf("Codex config override conflicts with the selected provider or model")
	}
	return nil
}

func safeConfigKey(key string) bool {
	for _, r := range key {
		if r != '_' && r != '-' && !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') {
			return false
		}
	}
	return key != ""
}

func responsesURL(base string) (string, error) {
	endpoint, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("invalid Responses endpoint")
	}
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/responses"
	if endpoint.RawPath != "" {
		endpoint.RawPath = strings.TrimRight(endpoint.RawPath, "/") + "/responses"
	}
	return endpoint.String(), nil
}
