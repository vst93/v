package plugin_lcwpm

import (
	"net/url"
	"os"
	"regexp"
	"strings"
)

var azureResource = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
var azureVersion = regexp.MustCompile(`^(?:v1|[0-9]{4}-[0-9]{2}-[0-9]{2}(?:-preview)?)$`)

func azureHost(host string) bool {
	host = strings.ToLower(host)
	return strings.HasSuffix(host, ".openai.azure.com") || strings.HasSuffix(host, ".cognitiveservices.azure.com") ||
		strings.HasSuffix(host, ".ai.azure.com")
}

func resolveAzureEndpoint(m *ResolvedModel) {
	if m.API.Value != "azure-openai-responses" {
		return
	}
	// Pi 1.8.0 uses OpenAI SDK 7.59.0. Its Azure client sends Responses
	// directly under the base URL and adds api-version and the api-key header.
	base := strings.TrimSpace(os.Getenv("AZURE_OPENAI_BASE_URL"))
	if base == "" {
		if resource := os.Getenv("AZURE_OPENAI_RESOURCE_NAME"); resource != "" {
			if !azureResource.MatchString(resource) {
				m.issues = append(m.issues, "invalid Azure resource name")
				return
			}
			base = "https://" + resource + ".openai.azure.com/openai/v1"
		}
	}
	if base != "" {
		m.BaseURL = supplied(base, inherited)
	}
	u, err := url.Parse(m.BaseURL.Value)
	if err != nil || u.Hostname() == "" {
		return
	}
	if azureHost(u.Hostname()) {
		switch strings.TrimRight(u.Path, "/") {
		case "", "/openai", "/openai/v1/responses":
			u.Path, u.RawPath = "/openai/v1", ""
		}
	}
	if strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/responses") {
		m.issues = append(m.issues, "Azure baseUrl must identify a base path")
		return
	}
	m.BaseURL.Value = strings.TrimRight(u.String(), "/")
	for _, entry := range strings.Split(os.Getenv("AZURE_OPENAI_DEPLOYMENT_NAME_MAP"), ",") {
		id, deployment, ok := strings.Cut(entry, "=")
		if ok && strings.TrimSpace(id) == m.ID.Model && strings.TrimSpace(deployment) != m.ID.Model {
			m.issues = append(m.issues, "Azure deployment alias would change the selected model ID")
			return
		}
	}
	version := os.Getenv("AZURE_OPENAI_API_VERSION")
	if version == "" {
		version = "v1"
	}
	if !azureVersion.MatchString(version) {
		m.issues = append(m.issues, "unsupported Azure API version format")
		return
	}
	m.azureAPIVersion = version
}
