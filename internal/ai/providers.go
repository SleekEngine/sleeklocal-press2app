package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

var geminiModelNameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func safeGeminiModelSegment(model string) (string, error) {
	m := strings.TrimSpace(model)
	if m == "" || strings.Contains(m, "..") || !geminiModelNameRe.MatchString(m) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid Gemini model name %q.", model), "Use a valid model identifier like gemini-2.5-flash.", false)
	}
	return url.PathEscape(m), nil
}

const (
	DefaultGeminiModel    = "gemini-2.5-flash"
	DefaultOpenAIModel    = "gpt-4o-mini"
	DefaultAnthropicModel = "claude-sonnet-4-5"
	DefaultOllamaModel    = "llama3.2"
	DefaultOllamaURL      = "http://127.0.0.1:11434"
)

// ProviderEndpoints allows unit tests to redirect provider HTTP calls to httptest.Server instances.
type ProviderEndpoints struct {
	GeminiBaseURL    string
	OpenAIBaseURL    string
	AnthropicBaseURL string
	OllamaBaseURL    string
}

func defaultEndpoints() ProviderEndpoints {
	return ProviderEndpoints{
		GeminiBaseURL:    "https://generativelanguage.googleapis.com",
		OpenAIBaseURL:    "https://api.openai.com",
		AnthropicBaseURL: "https://api.anthropic.com",
		OllamaBaseURL:    DefaultOllamaURL,
	}
}

func normalizeProviderName(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "gemini", "google":
		return "gemini"
	case "openai", "gpt":
		return "openai"
	case "anthropic", "claude":
		return "anthropic"
	case "ollama", "ollama_url", "local":
		return "ollama"
	default:
		return "gemini"
	}
}

func defaultModelFor(provider string) string {
	switch provider {
	case "openai":
		return DefaultOpenAIModel
	case "anthropic":
		return DefaultAnthropicModel
	case "ollama":
		return DefaultOllamaModel
	default:
		return DefaultGeminiModel
	}
}

func (e *Engine) resolveOllamaURL() string {
	if e.endpoints.OllamaBaseURL != "" && e.endpoints.OllamaBaseURL != DefaultOllamaURL {
		return strings.TrimRight(e.endpoints.OllamaBaseURL, "/")
	}
	if e.secrets != nil {
		if val, ok, err := e.secrets.GetSecret("ollama_url"); err == nil && ok && strings.TrimSpace(val) != "" {
			return strings.TrimRight(strings.TrimSpace(val), "/")
		}
	}
	return DefaultOllamaURL
}

// DiscoverOllamaModels queries GET <ollama_url>/api/tags to discover locally installed Ollama models.
func (e *Engine) DiscoverOllamaModels(ctx context.Context) OllamaModelsResponse {
	base := e.resolveOllamaURL()
	reqCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, base+"/api/tags", nil)
	if err != nil {
		return OllamaModelsResponse{URL: base, Reachable: false, Models: []string{}, Message: ipc.RedactString(err.Error())}
	}
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return OllamaModelsResponse{
			URL:       base,
			Reachable: false,
			Models:    []string{},
			Message:   fmt.Sprintf("Ollama not reachable at %s (start Ollama locally or set custom URL).", base),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return OllamaModelsResponse{
			URL:       base,
			Reachable: false,
			Models:    []string{},
			Message:   fmt.Sprintf("Ollama returned HTTP %d.", resp.StatusCode),
		}
	}

	var parsed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&parsed); err != nil {
		return OllamaModelsResponse{URL: base, Reachable: true, Models: []string{}, Message: "Connected to Ollama, could not decode tags list."}
	}
	names := make([]string, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		if strings.TrimSpace(m.Name) != "" {
			names = append(names, strings.TrimSpace(m.Name))
		}
	}
	msg := fmt.Sprintf("Found %d local Ollama model(s).", len(names))
	if len(names) == 0 {
		msg = "Ollama is running, but no models are pulled yet (run `ollama pull llama3.2`)."
	}
	return OllamaModelsResponse{
		URL:       base,
		Reachable: true,
		Models:    names,
		Message:   msg,
	}
}

// TestConnection tests live connectivity for gemini, openai, anthropic, or ollama using DPAPI-stored secrets.
func (e *Engine) TestConnection(ctx context.Context, req TestConnectionRequest) TestConnectionResponse {
	provider := normalizeProviderName(req.Provider)
	started := time.Now()
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = defaultModelFor(provider)
	}

	if provider == "ollama" {
		disc := e.DiscoverOllamaModels(ctx)
		chosen := model
		if len(disc.Models) > 0 {
			chosen = disc.Models[0]
		}
		return TestConnectionResponse{
			Provider:   "ollama",
			OK:         disc.Reachable,
			Model:      chosen,
			Models:     disc.Models,
			LatencyMS:  time.Since(started).Milliseconds(),
			Message:    disc.Message,
			Configured: true,
		}
	}

	if e.secrets == nil {
		return TestConnectionResponse{Provider: provider, OK: false, Configured: false, Message: "Secret vault is unavailable."}
	}
	apiKey, ok, err := e.secrets.GetSecret(provider)
	if err != nil {
		return TestConnectionResponse{Provider: provider, OK: false, Configured: false, Message: ipc.RedactString(err.Error())}
	}
	if !ok || strings.TrimSpace(apiKey) == "" {
		return TestConnectionResponse{
			Provider:   provider,
			OK:         false,
			Configured: false,
			Message:    fmt.Sprintf("No %s API key saved yet in Windows DPAPI vault.", provider),
		}
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var httpReq *http.Request
	switch provider {
	case "gemini":
		safeModel, mErr := safeGeminiModelSegment(model)
		if mErr != nil {
			return TestConnectionResponse{Provider: provider, OK: false, Configured: true, Message: mErr.Error()}
		}
		targetURL := fmt.Sprintf("%s/v1beta/models/%s", strings.TrimRight(e.endpoints.GeminiBaseURL, "/"), safeModel)
		httpReq, err = http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
		if err == nil {
			httpReq.Header.Set("x-goog-api-key", apiKey)
		}
	case "openai":
		url := fmt.Sprintf("%s/v1/models", strings.TrimRight(e.endpoints.OpenAIBaseURL, "/"))
		httpReq, err = http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
		if err == nil {
			httpReq.Header.Set("Authorization", "Bearer "+apiKey)
		}
	case "anthropic":
		url := fmt.Sprintf("%s/v1/models", strings.TrimRight(e.endpoints.AnthropicBaseURL, "/"))
		httpReq, err = http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
		if err == nil {
			httpReq.Header.Set("x-api-key", apiKey)
			httpReq.Header.Set("anthropic-version", "2023-06-01")
		}
	}
	if err != nil {
		return TestConnectionResponse{Provider: provider, OK: false, Configured: true, Message: ipc.RedactString(err.Error())}
	}

	resp, err := e.httpClient.Do(httpReq)
	if err != nil {
		return TestConnectionResponse{
			Provider:   provider,
			OK:         false,
			Configured: true,
			LatencyMS:  time.Since(started).Milliseconds(),
			Message:    fmt.Sprintf("Connection failed: %s", ipc.RedactString(err.Error())),
		}
	}
	defer resp.Body.Close()

	latency := time.Since(started).Milliseconds()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		// Validate that HTTP 200 responses decode as valid JSON (reject truncated or HTML proxy 200 bodies;).
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		if readErr != nil {
			return TestConnectionResponse{
				Provider:   provider,
				OK:         false,
				Model:      model,
				LatencyMS:  latency,
				Configured: true,
				Message:    fmt.Sprintf("Failed reading %s response: %s", provider, ipc.RedactString(readErr.Error())),
			}
		}
		var parsed map[string]any
		if len(bytes.TrimSpace(body)) == 0 || json.Unmarshal(body, &parsed) != nil {
			return TestConnectionResponse{
				Provider:   provider,
				OK:         false,
				Model:      model,
				LatencyMS:  latency,
				Configured: true,
				Message:    fmt.Sprintf("%s returned HTTP %d with invalid or truncated JSON response.", provider, resp.StatusCode),
			}
		}
		return TestConnectionResponse{
			Provider:   provider,
			OK:         true,
			Model:      model,
			LatencyMS:  latency,
			Configured: true,
			Message:    fmt.Sprintf("Connected to %s (%s) in %d ms.", provider, model, latency),
		}
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return TestConnectionResponse{
			Provider:   provider,
			OK:         false,
			Model:      model,
			LatencyMS:  latency,
			Configured: true,
			Message:    fmt.Sprintf("Authentication rejected by %s (HTTP %d). Check your DPAPI key.", provider, resp.StatusCode),
		}
	}
	return TestConnectionResponse{
		Provider:   provider,
		OK:         false,
		Model:      model,
		LatencyMS:  latency,
		Configured: true,
		Message:    fmt.Sprintf("%s returned HTTP %d.", provider, resp.StatusCode),
	}
}

func (e *Engine) callProvider(ctx context.Context, provider, model, systemPrompt, userPrompt string) (string, string, error) {
	provider = normalizeProviderName(provider)
	if strings.TrimSpace(model) == "" {
		model = defaultModelFor(provider)
	}

	switch provider {
	case "gemini":
		key, ok, err := e.readProviderKey("gemini")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callGemini(ctx, key, model, systemPrompt, userPrompt)
		return text, model, err

	case "openai":
		key, ok, err := e.readProviderKey("openai")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callOpenAI(ctx, key, model, systemPrompt, userPrompt)
		return text, model, err

	case "anthropic":
		key, ok, err := e.readProviderKey("anthropic")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callAnthropic(ctx, key, model, systemPrompt, userPrompt)
		return text, model, err

	case "ollama":
		if strings.TrimSpace(model) == "" || model == DefaultOllamaModel {
			disc := e.DiscoverOllamaModels(ctx)
			if !disc.Reachable {
				return "", model, errProviderNotConfigured
			}
			if len(disc.Models) > 0 && model == DefaultOllamaModel {
				model = disc.Models[0]
			}
		}
		text, err := e.callOllama(ctx, model, systemPrompt, userPrompt)
		return text, model, err

	default:
		return "", model, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported AI provider %q.", provider), "", false)
	}
}

var errProviderNotConfigured = errors.New("ai provider not configured")

func (e *Engine) readProviderKey(provider string) (string, bool, error) {
	if e.secrets == nil {
		return "", false, nil
	}
	return e.secrets.GetSecret(provider)
}

func (e *Engine) callGemini(ctx context.Context, apiKey, model, systemPrompt, userPrompt string) (string, error) {
	safeModel, err := safeGeminiModelSegment(model)
	if err != nil {
		return "", err
	}
	targetURL := fmt.Sprintf("%s/v1beta/models/%s:generateContent", strings.TrimRight(e.endpoints.GeminiBaseURL, "/"), safeModel)
	bodyObj := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		},
		"contents": []map[string]any{
			{
				"role":  "user",
				"parts": []map[string]string{{"text": userPrompt}},
			},
		},
		"generationConfig": map[string]any{
			"temperature":      0.2,
			"responseMimeType": "application/json",
		},
	}
	raw, err := e.doJSONPost(ctx, targetURL, map[string]string{
		"Content-Type":   "application/json",
		"x-goog-api-key": apiKey,
	}, bodyObj)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decode gemini response: %w", err)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("gemini returned an empty response")
	}
	return parsed.Candidates[0].Content.Parts[0].Text, nil
}

func (e *Engine) callOpenAI(ctx context.Context, apiKey, model, systemPrompt, userPrompt string) (string, error) {
	targetURL := fmt.Sprintf("%s/v1/chat/completions", strings.TrimRight(e.endpoints.OpenAIBaseURL, "/"))
	bodyObj := map[string]any{
		"model":           model,
		"temperature":     0.2,
		"response_format": map[string]string{"type": "json_object"},
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	}
	raw, err := e.doJSONPost(ctx, targetURL, map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + apiKey,
	}, bodyObj)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decode openai response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("openai returned an empty response")
	}
	return parsed.Choices[0].Message.Content, nil
}

func (e *Engine) callAnthropic(ctx context.Context, apiKey, model, systemPrompt, userPrompt string) (string, error) {
	targetURL := fmt.Sprintf("%s/v1/messages", strings.TrimRight(e.endpoints.AnthropicBaseURL, "/"))
	bodyObj := map[string]any{
		"model":       model,
		"max_tokens":  2048,
		"temperature": 0.2,
		"system":      systemPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": userPrompt},
		},
	}
	raw, err := e.doJSONPost(ctx, targetURL, map[string]string{
		"Content-Type":      "application/json",
		"x-api-key":         apiKey,
		"anthropic-version": "2023-06-01",
	}, bodyObj)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decode anthropic response: %w", err)
	}
	for _, c := range parsed.Content {
		if strings.TrimSpace(c.Text) != "" {
			return c.Text, nil
		}
	}
	return "", errors.New("anthropic returned an empty response")
}

func (e *Engine) callOllama(ctx context.Context, model, systemPrompt, userPrompt string) (string, error) {
	targetURL := e.resolveOllamaURL() + "/api/chat"
	bodyObj := map[string]any{
		"model":  model,
		"stream": false,
		"format": "json",
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	}
	raw, err := e.doJSONPost(ctx, targetURL, map[string]string{
		"Content-Type": "application/json",
	}, bodyObj)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decode ollama response: %w", err)
	}
	if strings.TrimSpace(parsed.Message.Content) == "" {
		return "", errors.New("ollama returned an empty response")
	}
	return parsed.Message.Content, nil
}

func (e *Engine) doJSONPost(ctx context.Context, url string, headers map[string]string, payload any) ([]byte, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, errors.New(ipc.RedactString(err.Error()))
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := e.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, context.Canceled
		}
		return nil, ipc.NewError(ipc.CodeNetworkError, "AI provider request failed: "+ipc.RedactString(err.Error()), "Check your internet connection or local Ollama server.", true)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := strings.TrimSpace(ipc.RedactString(string(respBytes)))
		if len(snippet) > 220 {
			snippet = snippet[:220] + "..."
		}
		return nil, ipc.NewError(
			ipc.CodeNetworkError,
			fmt.Sprintf("AI provider returned HTTP %d: %s", resp.StatusCode, snippet),
			"Verify your API key in DPAPI Vault and selected model name.",
			resp.StatusCode >= 500 || resp.StatusCode == 429,
		)
	}
	return respBytes, nil
}
