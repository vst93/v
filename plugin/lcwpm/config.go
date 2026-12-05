package plugin_lcwpm

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

type source string

const (
	explicit   source = "explicit"
	inherited  source = "inherited"
	builtin    source = "built-in"
	defaulted  source = "default"
	unresolved source = "unresolved"
)

type field[T any] struct {
	Value  T
	Source source
}

// Keeping raw JSON distinguishes an omitted field from null, false and zero.
type RawModel map[string]json.RawMessage

type modelID struct{ Provider, Model string }

func (id modelID) String() string { return safeText(id.Provider) + "/" + safeText(id.Model) }

type ResolvedModel struct {
	ID                       modelID
	Name, API, BaseURL       field[string]
	Reasoning, AuthHeader    field[bool]
	ContextWindow, MaxTokens field[int64]
	Input                    field[[]string]
	Cost, Compat             field[RawModel]
	ThinkingLevelMap         field[map[string]*string]
	SamplingParams           field[RawModel]
	SamplingByLevel          field[RawModel]
	PromptCache, InputLimits field[RawModel]
	Headers                  field[map[string]string]
	auth                     credential
	azureAPIVersion          string
	issues, warnings         []string
	probe                    probeResult
}

type configuration struct {
	path, pathSource, authPath string
	notes                      []string
	models                     []*ResolvedModel
}

func configPath(override string) (string, string, error) {
	path, origin := override, "--config"
	if path == "" {
		if dir := os.Getenv("PI_CODING_AGENT_DIR"); dir != "" {
			path, origin = filepath.Join(dir, "models.json"), "PI_CODING_AGENT_DIR"
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", "", fmt.Errorf("find Pi config directory: %w", err)
			}
			path, origin = filepath.Join(home, ".pi", "agent", "models.json"), "default"
		}
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", "", fmt.Errorf("expand Pi config path: %w", err)
		}
		path = filepath.Join(home, path[2:])
	}
	path, err := filepath.Abs(path)
	return path, origin, err
}

func readObject(path string, comments bool) (RawModel, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if comments {
		data = stripJSONComments(data)
	}
	var object RawModel
	if err := json.Unmarshal(data, &object); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			// SyntaxError can quote arbitrary source bytes. Report the location only.
			return nil, fmt.Errorf("invalid JSON at byte %d", syntax.Offset)
		}
		return nil, errors.New("expected a JSON object")
	}
	if object == nil {
		return nil, errors.New("expected a JSON object")
	}
	return object, nil
}

func stripJSONComments(data []byte) []byte {
	for i := 0; i < len(data); i++ {
		switch {
		case data[i] == '"':
			for i++; i < len(data) && data[i] != '"'; i++ {
				if data[i] == '\\' {
					i++
				}
			}
		case i+1 < len(data) && data[i] == '/' && data[i+1] == '/':
			for ; i < len(data) && data[i] != '\n' && data[i] != '\r'; i++ {
				data[i] = ' '
			}
		case i+1 < len(data) && data[i] == '/' && data[i+1] == '*':
			start := i
			for i += 2; i+1 < len(data) && (data[i] != '*' || data[i+1] != '/'); i++ {
			}
			if i+1 >= len(data) {
				return data
			}
			i++
			for j := start; j <= i; j++ {
				if data[j] != '\n' && data[j] != '\r' {
					data[j] = ' '
				}
			}
		}
	}
	return data
}

func loadConfiguration(override string) (*configuration, error) {
	path, origin, err := configPath(override)
	if err != nil {
		return nil, err
	}
	root, err := readObject(path, true)
	if err != nil {
		return nil, fmt.Errorf("read Pi models at %q: %w", path, err)
	}
	var providers map[string]json.RawMessage
	if err := json.Unmarshal(root["providers"], &providers); err != nil || providers == nil {
		return nil, fmt.Errorf("Pi models at %q require a providers object", path)
	}
	config := &configuration{path: path, pathSource: origin, authPath: filepath.Join(filepath.Dir(path), "auth.json")}
	auth, authErr := readObject(config.authPath, false)
	if authErr != nil && !errors.Is(authErr, os.ErrNotExist) {
		config.notes = append(config.notes, fmt.Sprintf("Pi credentials at %q: %v", config.authPath, authErr))
	}

	catalog, err := readCatalog()
	if err != nil {
		config.notes = append(config.notes, "Embedded Pi model catalog unavailable")
	}
	for _, provider := range slices.Sorted(maps.Keys(providers)) {
		var metadata catalogProvider
		if entry := catalog[provider]; entry != nil {
			if err := json.Unmarshal(entry, &metadata); err != nil {
				metadata = catalogProvider{}
				config.notes = append(config.notes, "Embedded metadata unavailable for "+safeText(provider))
			}
		}
		models, notes := resolveProvider(provider, providers[provider], auth[provider], metadata, authErr)
		config.models = append(config.models, models...)
		config.notes = append(config.notes, notes...)
	}
	return config, nil
}

func decodeField[T any](m *ResolvedModel, raw RawModel, key string, origin source, valid func(T) bool) field[T] {
	value, ok := raw[key]
	var result T
	if !ok {
		return field[T]{Source: unresolved}
	}
	if bytes.Equal(bytes.TrimSpace(value), []byte("null")) || json.Unmarshal(value, &result) != nil ||
		(valid != nil && !valid(result)) {
		message := "invalid " + key
		switch key {
		case "reasoning", "thinkingLevelMap", "samplingParams", "samplingParamsByThinkingLevel":
			m.warnings = append(m.warnings, message)
		default:
			m.issues = append(m.issues, message)
		}
		return field[T]{Source: unresolved}
	}
	return field[T]{Value: result, Source: origin}
}

func fallback[T any](values ...field[T]) field[T] {
	for _, value := range values {
		if value.Source != unresolved {
			return value
		}
	}
	return field[T]{Source: unresolved}
}

func modelField[T any](m *ResolvedModel, raw RawModel, key string, origin source, prev field[T], valid func(T) bool) field[T] {
	if _, ok := raw[key]; !ok {
		return prev
	}
	return decodeField(m, raw, key, origin, valid)
}

func supplied[T any](value T, origin source) field[T] { return field[T]{value, origin} }

func regularString(s string) bool {
	return strings.TrimSpace(s) != "" && strings.IndexFunc(s, unicode.IsControl) == -1
}

func safeText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, s)
}

func validInput(values []string) bool {
	for _, value := range values {
		if value != "text" && value != "image" {
			return false
		}
	}
	return true
}

func validThinking(values map[string]*string) bool {
	for level, value := range values {
		if slices.Contains(thinkingLevels, level) && value != nil && !regularString(*value) {
			return false
		}
	}
	return true
}

var thinkingLevels = []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}

func defaults(id modelID) *ResolvedModel {
	return &ResolvedModel{
		ID: id, Name: supplied(id.Model, defaulted),
		Reasoning: supplied(false, defaulted), AuthHeader: supplied(false, defaulted),
		Input:         supplied([]string{"text"}, defaulted),
		ContextWindow: supplied(int64(128000), defaulted), MaxTokens: supplied(int64(16384), defaulted),
		Cost:        supplied(RawModel{"input": json.RawMessage("0"), "output": json.RawMessage("0"), "cacheRead": json.RawMessage("0"), "cacheWrite": json.RawMessage("0")}, defaulted),
		Headers:     supplied(map[string]string(nil), defaulted),
		Compat:      supplied(RawModel(nil), unresolved),
		PromptCache: supplied(RawModel(nil), unresolved), InputLimits: supplied(RawModel(nil), unresolved),
		SamplingParams: supplied(RawModel(nil), unresolved), SamplingByLevel: supplied(RawModel(nil), unresolved),
		ThinkingLevelMap: supplied(map[string]*string(nil), unresolved),
	}
}

func applyModel(m *ResolvedModel, raw RawModel, origin source, override bool) {
	m.Name = modelField(m, raw, "name", origin, m.Name, regularString)
	m.Reasoning = modelField(m, raw, "reasoning", origin, m.Reasoning, nil)
	m.Input = modelField(m, raw, "input", origin, m.Input, validInput)
	m.ContextWindow = modelField(m, raw, "contextWindow", origin, m.ContextWindow, func(n int64) bool { return n > 0 })
	m.MaxTokens = modelField(m, raw, "maxTokens", origin, m.MaxTokens, func(n int64) bool { return n > 0 })
	m.Cost = mergeObject(m, raw, "cost", origin, m.Cost, override)
	validateCost(m, override)
	m.Compat = mergeObject(m, raw, "compat", origin, m.Compat, true, "openRouterRouting", "vercelGatewayRouting", "chatTemplateKwargs", "chatTemplateArgs")
	m.PromptCache = mergeObject(m, raw, "promptCache", origin, m.PromptCache, override)
	m.InputLimits = mergeObject(m, raw, "inputLimits", origin, m.InputLimits, override, "images")
	m.SamplingParams = mergeObject(m, raw, "samplingParams", origin, m.SamplingParams, override)
	m.SamplingByLevel = mergeObject(m, raw, "samplingParamsByThinkingLevel", origin, m.SamplingByLevel, override, thinkingLevels...)
	thinking := decodeField(m, raw, "thinkingLevelMap", origin, validThinking)
	if thinking.Source != unresolved {
		merged := maps.Clone(m.ThinkingLevelMap.Value)
		if merged == nil {
			merged = make(map[string]*string)
		}
		maps.Copy(merged, thinking.Value)
		m.ThinkingLevelMap = supplied(merged, origin)
	}
	m.Headers = mergeHeaders(m, raw, origin, m.Headers)
}

func mergeObject(m *ResolvedModel, raw RawModel, key string, origin source, base field[RawModel], merge bool, nested ...string) field[RawModel] {
	next := decodeField[RawModel](m, raw, key, origin, nil)
	if next.Source == unresolved {
		return base
	}
	if !merge || base.Value == nil {
		return next
	}
	out := maps.Clone(base.Value)
	maps.Copy(out, next.Value)
	for _, child := range nested {
		before, after := base.Value[child], next.Value[child]
		if before == nil || after == nil {
			continue
		}
		var oldObject, newObject RawModel
		if json.Unmarshal(before, &oldObject) == nil && oldObject != nil &&
			json.Unmarshal(after, &newObject) == nil && newObject != nil {
			if key == "inputLimits" && child == "images" {
				oldObject["resize"] = mergeObject(m, newObject, "resize", origin, supplied(rawObject(oldObject["resize"]), origin), true).ValueJSON()
				delete(newObject, "resize")
			}
			maps.Copy(oldObject, newObject)
			out[child], _ = json.Marshal(oldObject)
		}
	}
	return supplied(out, origin)
}

func rawObject(raw json.RawMessage) RawModel {
	var out RawModel
	if json.Unmarshal(raw, &out) != nil {
		return nil
	}
	return out
}

func (f field[T]) ValueJSON() json.RawMessage {
	value, _ := json.Marshal(f.Value)
	return value
}

func validateCost(m *ResolvedModel, partial bool) {
	if m.Cost.Value == nil {
		return
	}
	for _, key := range []string{"input", "output", "cacheRead", "cacheWrite", "imageOutput"} {
		value := decodeField[float64](m, m.Cost.Value, key, m.Cost.Source, func(n float64) bool { return n >= 0 })
		if value.Source == unresolved && !partial && key != "imageOutput" {
			m.issues = append(m.issues, "missing or invalid cost."+key)
		}
	}
}

func mergeHeaders(m *ResolvedModel, raw RawModel, origin source, base field[map[string]string]) field[map[string]string] {
	headers := decodeField[RawModel](m, raw, "headers", origin, nil)
	if headers.Source == unresolved {
		return base
	}
	out := maps.Clone(base.Value)
	if out == nil {
		out = make(map[string]string)
	}
	seen := make(map[string]bool)
	for _, name := range slices.Sorted(maps.Keys(headers.Value)) {
		normalized := strings.ToLower(name)
		if !validHeaderName(name) || seen[normalized] {
			m.issues = append(m.issues, "invalid or duplicate HTTP header name")
			continue
		}
		seen[normalized] = true
		value := decodeField[string](m, RawModel{"header value": headers.Value[name]}, "header value", origin, nil)
		out[normalized] = value.Value
	}
	return supplied(out, origin)
}

func resolveProvider(provider string, raw, authRaw json.RawMessage, catalog catalogProvider, authErr error) ([]*ResolvedModel, []string) {
	config := &ResolvedModel{}
	p := rawObject(raw)
	if p == nil {
		config.issues = append(config.issues, "invalid provider object")
	}
	if !regularString(provider) || strings.Contains(provider, "/") || strings.HasPrefix(provider, "-") {
		config.issues = append(config.issues, "invalid provider ID (must not contain '/' or start with '-')")
	}
	providerAPI := decodeField(config, p, "api", inherited, regularString)
	providerURL := decodeField(config, p, "baseUrl", inherited, regularString)
	authHeader := fallback(decodeField[bool](config, p, "authHeader", inherited, nil), supplied(false, defaulted))
	oauth := decodeField(config, p, "oauth", inherited, regularString)
	if oauth.Source != unresolved {
		config.issues = append(config.issues, "Pi provider OAuth is unsupported")
	}
	definitions := decodeField[[]json.RawMessage](config, p, "models", inherited, nil)
	overrides := decodeField[RawModel](config, p, "modelOverrides", inherited, nil)

	models := make(map[string]*ResolvedModel)
	baseLayer := make([]*ResolvedModel, 0, len(catalog.Models))
	for _, definition := range catalog.Models {
		modelName := decodeField(config, definition, "id", builtin, regularString).Value
		m := defaults(modelID{provider, modelName})
		m.API = decodeField(m, definition, "api", builtin, regularString)
		m.BaseURL = fallback(providerURL, decodeField[string](m, definition, "baseUrl", builtin, nil))
		applyModel(m, definition, builtin, false)
		m.Compat = mergeObject(m, p, "compat", inherited, m.Compat, true, "openRouterRouting", "vercelGatewayRouting", "chatTemplateKwargs", "chatTemplateArgs")
		m.Headers = mergeHeaders(m, p, inherited, m.Headers)
		models[modelName] = m
		baseLayer = append(baseLayer, m)
		if override, ok := overrides.Value[modelName]; ok {
			if object := rawObject(override); object != nil {
				applyModel(m, object, explicit, true)
			} else {
				m.issues = append(m.issues, "invalid modelOverrides entry")
			}
		}
	}

	var notes []string
	firstDefinitions := make(map[string]RawModel)
	for index, definition := range definitions.Value {
		rawModel := rawObject(definition)
		m := defaults(modelID{Provider: provider})
		m.ID.Model = decodeField(m, rawModel, "id", explicit, regularString).Value
		identity := m.ID.Model
		if identity == "" {
			identity = fmt.Sprintf("(models[%d])", index)
			m.ID.Model = identity
			m.issues = append(m.issues, "missing or invalid model id")
		} else if first, duplicate := firstDefinitions[identity]; duplicate {
			notes = append(notes, fmt.Sprintf("Duplicate %s at models[%d]. Pi uses the last model definition and first model headers.", m.ID, index))
			if headers, ok := first["headers"]; ok {
				rawModel["headers"] = headers
			} else {
				delete(rawModel, "headers")
			}
		} else {
			firstDefinitions[identity] = rawModel
		}
		m.Name.Value = m.ID.Model
		api := decodeField(m, rawModel, "api", explicit, regularString)
		baseURL := decodeField(m, rawModel, "baseUrl", explicit, regularString)
		base := findDefaults(baseLayer, m.ID.Model, fallback(api, providerAPI).Value)
		m.API = fallback(api, providerAPI, base.API)
		m.BaseURL = fallback(baseURL, providerURL, base.BaseURL)
		m.Compat = mergeObject(m, p, "compat", inherited, m.Compat, true)
		m.Headers = mergeHeaders(m, p, inherited, m.Headers)
		applyModel(m, rawModel, explicit, false)
		models[identity] = m
	}
	if len(models) == 0 {
		m := defaults(modelID{provider, "(no models)"})
		m.API, m.BaseURL = providerAPI, providerURL
		m.issues = append(m.issues, "no declared models or built-in Pi model metadata")
		models[""] = m
	}
	result := make([]*ResolvedModel, 0, len(models))
	for _, id := range slices.Sorted(maps.Keys(models)) {
		m := models[id]
		m.AuthHeader = authHeader
		m.issues = append(m.issues, config.issues...)
		resolveAzureEndpoint(m)
		if m.API.Source == unresolved || m.BaseURL.Value == "" {
			m.issues = append(m.issues, "missing API or baseUrl and no usable Pi built-in metadata")
		}
		checkEndpoint(m)
		resolveAuth(m, p, authRaw, catalog, authErr)
		checkMapping(m)
		result = append(result, m)
	}
	return result, notes
}

func findDefaults(models []*ResolvedModel, id, api string) ResolvedModel {
	for _, candidate := range models {
		if candidate.ID.Model == id {
			return *candidate
		}
	}
	for _, match := range []string{api, "openai-completions"} {
		for _, candidate := range models {
			if candidate.API.Value == match {
				return *candidate
			}
		}
	}
	if len(models) > 0 {
		return *models[0]
	}
	return ResolvedModel{API: supplied("", unresolved), BaseURL: supplied("", unresolved)}
}

func sortModels(models []*ResolvedModel) {
	slices.SortStableFunc(models, func(a, b *ResolvedModel) int {
		if order := cmp.Compare(statusRank(a), statusRank(b)); order != 0 {
			return order
		}
		if order := cmp.Compare(a.ID.Provider, b.ID.Provider); order != 0 {
			return order
		}
		return cmp.Compare(a.ID.Model, b.ID.Model)
	})
}
