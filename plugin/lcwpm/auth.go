package plugin_lcwpm

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
)

type credential struct {
	bearer  string
	headers map[string]string
	source  source
	label   string
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*`)

var officialLoginEnv = map[string]bool{
	"CODEX_API_KEY": true, "OPENAI_API_KEY": true, "OPENAI_ACCESS_TOKEN": true,
	"CODEX_ACCESS_TOKEN": true, "CHATGPT_ACCESS_TOKEN": true,
}

func resolveValue(template string, env map[string]string, allowOpenAI bool) (string, error) {
	if strings.HasPrefix(template, "!") {
		return "", errors.New("Pi !command credentials and headers are unsupported")
	}
	var expanded strings.Builder
	for len(template) > 0 {
		before, rest, found := strings.Cut(template, "$")
		expanded.WriteString(before)
		if !found {
			break
		}
		if strings.HasPrefix(rest, "$") || strings.HasPrefix(rest, "!") {
			expanded.WriteByte(rest[0])
			template = rest[1:]
			continue
		}

		name := envName.FindString(rest)
		literal := "$" + name
		if strings.HasPrefix(rest, "{") {
			end := strings.IndexByte(rest, '}')
			if end >= 0 {
				literal = "$" + rest[:end+1]
				candidate := rest[1:end]
				if candidate != "" && envName.FindString(candidate) == candidate {
					name = candidate
				}
			}
		}
		template = rest[len(literal)-1:]
		if name == "" {
			expanded.WriteString(literal)
			continue
		}
		if !allowOpenAI && officialLoginEnv[name] {
			return "", errors.New("official OpenAI credentials require the official API endpoint")
		}
		value := env[name]
		if value == "" {
			var set bool
			value, set = os.LookupEnv(name)
			switch {
			case !set:
				return "", fmt.Errorf("environment variable %s is unset", name)
			case value == "":
				return "", fmt.Errorf("environment variable %s is empty", name)
			}
		}
		expanded.WriteString(value)
	}
	return expanded.String(), nil
}

func checkEndpoint(m *ResolvedModel) {
	if m.BaseURL.Source == unresolved {
		return
	}
	u, err := url.Parse(m.BaseURL.Value)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Opaque != "" ||
		u.RawQuery != "" || u.ForceQuery || strings.Contains(m.BaseURL.Value, "#") ||
		(u.Scheme != "http" && u.Scheme != "https") {
		m.issues = append(m.issues, "baseUrl must be HTTP(S), without credentials, query or fragment")
		return
	}
	if u.Scheme == "http" && !loopback(u.Hostname()) {
		m.warnings = append(m.warnings, "cleartext HTTP sends credentials and requests without TLS")
	}
}

func loopback(host string) bool {
	return strings.EqualFold(host, "localhost") || (net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback())
}

func officialOpenAI(urlStr string) bool {
	u, err := url.Parse(urlStr)
	return err == nil && u.Scheme == "https" && strings.EqualFold(u.Hostname(), "api.openai.com") &&
		(u.Port() == "" || u.Port() == "443")
}

func validHeaderName(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			strings.ContainsRune("!#$%&'*+-.^_`|~", c) {
			continue
		}
		return false
	}
	return true
}

func validHeaderValue(s string) bool {
	return strings.TrimSpace(s) != "" && strings.IndexFunc(s, func(c rune) bool {
		return c < 32 && c != '\t' || c == 127
	}) == -1
}

func restrictedHeader(name string) bool {
	switch name {
	case "host", "connection", "content-length", "content-type", "transfer-encoding", "upgrade",
		"proxy-authorization", "proxy-connection", "trailer", "te", "expect", "accept":
		return true
	}
	return false
}

func resolveAuth(m *ResolvedModel, provider RawModel, stored json.RawMessage, catalog catalogProvider, authErr error) {
	var key string
	var err error
	allowOpenAI := officialOpenAI(m.BaseURL.Value)
	rawKey := decodeField(m, provider, "apiKey", inherited, regularString)
	m.auth = credential{source: unresolved, label: "missing", headers: make(map[string]string)}
	if authErr != nil && !errors.Is(authErr, os.ErrNotExist) {
		m.issues = append(m.issues, "cannot read credentials from auth.json")
		return
	}
	var storedEnv map[string]string
	switch {
	case stored != nil:
		obj := rawObject(stored)
		kind := decodeField(m, obj, "type", explicit, regularString)
		if kind.Value != "api_key" {
			m.issues = append(m.issues, "stored credential is not a reusable Pi API key")
			return
		}
		// A stored built-in key may have been issued for the official endpoint.
		if len(catalog.Models) > 0 && !catalogEndpoint(m, catalog.Models) {
			m.issues = append(m.issues, "built-in provider credentials cannot be reused at an overridden origin")
			return
		}
		value := decodeField(m, obj, "key", explicit, regularString)
		storedEnv = decodeField[map[string]string](m, obj, "env", explicit, nil).Value
		if value.Source == unresolved {
			m.issues = append(m.issues, "auth.json credential has no reusable API key")
			return
		}
		key, err = resolveValue(value.Value, storedEnv, allowOpenAI)
		m.auth.source, m.auth.label = explicit, "auth.json"
	case rawKey.Source != unresolved:
		key, err = resolveValue(rawKey.Value, nil, allowOpenAI)
		m.auth.source, m.auth.label = inherited, "models.json"
	default:
		for _, name := range catalog.EnvKeys {
			if value := os.Getenv(name); value != "" {
				if !catalogEndpoint(m, catalog.Models) {
					m.issues = append(m.issues, "official environment credentials require the built-in origin")
					return
				}
				key = value
				m.auth.source, m.auth.label = builtin, "provider environment"
				break
			}
		}
	}
	if err != nil {
		m.issues = append(m.issues, "API key "+err.Error())
		m.auth.source, m.auth.label = unresolved, "unresolved"
		return
	}
	if m.auth.source != unresolved && !validHeaderValue(key) {
		m.issues = append(m.issues, "API key resolved to an empty or invalid value")
		m.auth.source, m.auth.label = unresolved, "unresolved"
		return
	}
	for _, name := range slices.Sorted(maps.Keys(m.Headers.Value)) {
		if restrictedHeader(name) {
			m.issues = append(m.issues, "configured header cannot be mapped safely: "+name)
			continue
		}
		value, err := resolveValue(m.Headers.Value[name], storedEnv, allowOpenAI)
		switch {
		case err != nil:
			m.issues = append(m.issues, "HTTP header "+err.Error())
		case !validHeaderValue(value):
			m.issues = append(m.issues, "HTTP header resolves to an empty or invalid value")
		default:
			m.auth.headers[name] = value
		}
	}

	if m.API.Value == "azure-openai-responses" {
		if key == "" {
			m.issues = append(m.issues, "Azure Responses requires a static API key")
			return
		}
		if _, exists := m.auth.headers["api-key"]; !exists {
			m.auth.headers["api-key"] = key
		}
		if m.AuthHeader.Value {
			m.auth.headers["authorization"] = "Bearer " + key
		}
		return
	}
	if m.AuthHeader.Value && key == "" {
		m.issues = append(m.issues, "authHeader requires an API key")
		return
	}
	if m.AuthHeader.Value {
		delete(m.auth.headers, "authorization")
	}
	if m.auth.headers["authorization"] != "" {
		m.auth.source, m.auth.label = m.Headers.Source, "configured Authorization header"
		return
	}
	if key == "" {
		m.issues = append(m.issues, "missing API key or explicit Authorization header")
		return
	}
	m.auth.bearer = key
}

func catalogEndpoint(m *ResolvedModel, catalog []RawModel) bool {
	u, err := url.Parse(m.BaseURL.Value)
	if err != nil || u.Scheme != "https" {
		return false
	}
	if m.ID.Provider == "azure" && azureHost(u.Hostname()) && (u.Port() == "" || u.Port() == "443") {
		return true
	}
	for _, raw := range catalog {
		var endpoint string
		if err := json.Unmarshal(raw["baseUrl"], &endpoint); err != nil {
			continue
		}
		builtinURL, err := url.Parse(endpoint)
		if err == nil && strings.EqualFold(u.Host, builtinURL.Host) && u.Scheme == builtinURL.Scheme {
			return true
		}
	}
	return false
}

func (a credential) setRequestHeaders(header http.Header) {
	for name, value := range a.headers {
		header.Set(name, value)
	}
	if a.bearer != "" {
		header.Set("Authorization", "Bearer "+a.bearer)
	}
}
