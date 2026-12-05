package plugin_lcwpm

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

type probeResult string

const (
	probePassed      probeResult = "Responses probe passed"
	probeUnverified  probeResult = "unverified — Responses request failed"
	probeUnsupported probeResult = "disabled — Responses endpoint returned 404/405/501"
	probeCanceled    probeResult = "unverified — probe canceled"
)

func probeResponses(ctx context.Context, m *ResolvedModel) probeResult {
	if !m.canProbe() {
		return probeUnverified
	}
	endpoint, err := responsesURL(m.BaseURL.Value)
	if err != nil {
		return probeUnverified
	}
	body, err := json.Marshal(map[string]any{
		"model": m.ID.Model, "input": "Reply OK.", "max_output_tokens": 16, "store": false,
	})
	if err != nil {
		return probeUnverified
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return probeUnverified
	}
	req.Header.Set("Content-Type", "application/json")
	m.auth.setRequestHeaders(req.Header)
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true}
	client := &http.Client{
		Transport: transport, Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Do(req)
	if ctx.Err() != nil {
		if response != nil {
			response.Body.Close()
		}
		return probeCanceled
	}
	if err != nil {
		return probeUnverified
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusNotImplemented:
		return probeUnsupported
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return probeUnverified
	}
	var envelope struct {
		Object string            `json:"object"`
		ID     string            `json:"id"`
		Output []json.RawMessage `json:"output"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&envelope) != nil ||
		envelope.Object != "response" || envelope.ID == "" || envelope.Output == nil {
		return probeUnverified
	}
	return probePassed
}
