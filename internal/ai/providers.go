package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

var geminiModelNameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func safeGeminiModelSegment(model string) (string, error) {
	m := strings.TrimSpace(model)
	if m == "" || strings.Contains(m, "..") || !geminiModelNameRe.MatchString(m) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid Gemini model name %q.", model), "Use a valid model identifier like gemini-helium.", false)
	}
	return url.PathEscape(m), nil
}

// Verified active default models (latest balanced / flash-comparable flagship tiers).
const (
	DefaultGeminiModel     = "gemini-helium"
	DefaultOpenAIModel     = "gpt-6.2-sol"
	DefaultAnthropicModel  = "claude-sonnet-5-6"
	DefaultOpenRouterModel = "openrouter/auto"
	DefaultDeepSeekModel   = "deepseek-flash"
	DefaultXAIModel        = "grok-4.6"
	DefaultMistralModel    = "mistral-medium-latest"
	DefaultQwenModel       = "qwen-plus"
	DefaultOllamaModel     = "llama3.2"
	DefaultLMStudioModel   = "local-model"

	DefaultOllamaURL   = "http://127.0.0.1:11434"
	DefaultLMStudioURL = "http://127.0.0.1:1234/v1"

	DefaultQwenIntlURL = "https://dashscope-intl.aliyuncs.com/compatible-mode/v1"
	DefaultQwenUSURL   = "https://dashscope-us.aliyuncs.com/compatible-mode/v1"
	DefaultQwenCNURL   = "https://dashscope.aliyuncs.com/compatible-mode/v1"

	AnthropicAPIVersion = "2023-06-01"
	OpenRouterReferer   = "https://sleeklocal.com/press2app"
	OpenRouterTitle     = "SleekLocal Press2App"
)

// ProviderEndpoints allows unit tests to redirect provider HTTP calls to httptest.Server instances.
type ProviderEndpoints struct {
	GeminiBaseURL     string
	OpenAIBaseURL     string
	AnthropicBaseURL  string
	OpenRouterBaseURL string
	DeepSeekBaseURL   string
	XAIBaseURL        string
	MistralBaseURL    string
	QwenIntlBaseURL   string
	QwenUSBaseURL     string
	QwenCNBaseURL     string
	OllamaBaseURL     string
	LMStudioBaseURL   string
}

func defaultEndpoints() ProviderEndpoints {
	return ProviderEndpoints{
		GeminiBaseURL:     "https://generativelanguage.googleapis.com",
		OpenAIBaseURL:     "https://api.openai.com/v1",
		AnthropicBaseURL:  "https://api.anthropic.com",
		OpenRouterBaseURL: "https://openrouter.ai/api/v1",
		DeepSeekBaseURL:   "https://api.deepseek.com",
		XAIBaseURL:        "https://api.x.ai/v1",
		MistralBaseURL:    "https://api.mistral.ai/v1",
		QwenIntlBaseURL:   DefaultQwenIntlURL,
		QwenUSBaseURL:     DefaultQwenUSURL,
		QwenCNBaseURL:     DefaultQwenCNURL,
		OllamaBaseURL:     DefaultOllamaURL,
		LMStudioBaseURL:   DefaultLMStudioURL,
	}
}

func normalizeProviderName(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "gemini", "google":
		return "gemini"
	case "openai", "gpt", "chatgpt":
		return "openai"
	case "anthropic", "claude":
		return "anthropic"
	case "openrouter":
		return "openrouter"
	case "deepseek":
		return "deepseek"
	case "xai", "grok":
		return "xai"
	case "mistral":
		return "mistral"
	case "qwen", "qwen_region", "dashscope", "alibaba":
		return "qwen"
	case "ollama", "ollama_url", "local":
		return "ollama"
	case "lmstudio", "lmstudio_url", "lm-studio":
		return "lmstudio"
	case "custom", "custom_url", "custom_key", "custom_model", "openai-compatible":
		return "custom"
	default:
		return "gemini"
	}
}

func friendlyProviderTitle(provider string) string {
	switch normalizeProviderName(provider) {
	case "gemini":
		return "Google Gemini"
	case "openai":
		return "OpenAI (ChatGPT)"
	case "anthropic":
		return "Anthropic (Claude)"
	case "openrouter":
		return "OpenRouter"
	case "deepseek":
		return "DeepSeek"
	case "xai":
		return "xAI (Grok)"
	case "mistral":
		return "Mistral AI"
	case "qwen":
		return "Qwen (Alibaba Cloud)"
	case "ollama":
		return "Ollama (Local PC)"
	case "lmstudio":
		return "LM Studio (Local PC)"
	case "custom":
		return "Custom AI Provider"
	default:
		return provider
	}
}

func defaultModelFor(provider string) string {
	switch normalizeProviderName(provider) {
	case "openai":
		return DefaultOpenAIModel
	case "anthropic":
		return DefaultAnthropicModel
	case "openrouter":
		return DefaultOpenRouterModel
	case "deepseek":
		return DefaultDeepSeekModel
	case "xai":
		return DefaultXAIModel
	case "mistral":
		return DefaultMistralModel
	case "qwen":
		return DefaultQwenModel
	case "ollama":
		return DefaultOllamaModel
	case "lmstudio":
		return DefaultLMStudioModel
	case "custom":
		return ""
	default:
		return DefaultGeminiModel
	}
}

// CuratedModelsFor returns official active recommended models for each provider (newest balanced default first).
func CuratedModelsFor(provider string) []string {
	switch normalizeProviderName(provider) {
	case "gemini":
		return []string{"gemini-helium", "gemini-4-neon", "gemini-4-carbon"}
	case "openai":
		return []string{"gpt-6.2-sol", "gpt-6-luna", "gpt-6.3-astra"}
	case "anthropic":
		return []string{"claude-sonnet-5-6", "claude-haiku-5-5", "claude-opus-5-6", "claude-fable-5-2"}
	case "openrouter":
		return []string{"openrouter/auto", "google/gemini-helium", "anthropic/claude-sonnet-5-6", "openai/gpt-6.2-sol", "deepseek/deepseek-flash"}
	case "deepseek":
		return []string{"deepseek-flash", "deepseek-v4-pro"}
	case "xai":
		return []string{"grok-4.6", "grok-4.7", "grok-4.5"}
	case "mistral":
		return []string{"mistral-medium-latest", "mistral-small-latest", "mistral-large-latest", "devstral-latest"}
	case "qwen":
		return []string{"qwen-plus", "qwen-flash", "qwen-max"}
	default:
		return []string{}
	}
}

func normalizeReasoningEffort(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "minimal":
		return "minimal"
	case "low", "fast":
		return "low"
	case "high", "deep":
		return "high"
	default:
		return "medium"
	}
}

func normalizeQwenRegion(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "us", "virginia", "us-east-1":
		return "us"
	case "cn", "china", "beijing":
		return "cn"
	default:
		return "intl"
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

func (e *Engine) resolveLMStudioURL() string {
	if e.endpoints.LMStudioBaseURL != "" && e.endpoints.LMStudioBaseURL != DefaultLMStudioURL {
		return normalizeOpenAICompatBase(e.endpoints.LMStudioBaseURL)
	}
	if e.secrets != nil {
		if val, ok, err := e.secrets.GetSecret("lmstudio_url"); err == nil && ok && strings.TrimSpace(val) != "" {
			return normalizeOpenAICompatBase(val)
		}
	}
	return DefaultLMStudioURL
}

func (e *Engine) resolveQwenBaseURL() string {
	region := "intl"
	if e.secrets != nil {
		if val, ok, err := e.secrets.GetSecret("qwen_region"); err == nil && ok && strings.TrimSpace(val) != "" {
			region = normalizeQwenRegion(val)
		}
	}
	switch region {
	case "us":
		return strings.TrimRight(e.endpoints.QwenUSBaseURL, "/")
	case "cn":
		return strings.TrimRight(e.endpoints.QwenCNBaseURL, "/")
	default:
		return strings.TrimRight(e.endpoints.QwenIntlBaseURL, "/")
	}
}

func (e *Engine) resolveOpenAIBaseURL() string {
	base := strings.TrimRight(strings.TrimSpace(e.endpoints.OpenAIBaseURL), "/")
	if base == "" {
		return "https://api.openai.com/v1"
	}
	// Preserve httptest URLs (e.g. http://127.0.0.1:xxxxx) where callers pass host root without /v1.
	if strings.HasSuffix(base, "/v1") {
		return base
	}
	return base + "/v1"
}

func normalizeOpenAICompatBase(raw string) string {
	s := strings.TrimRight(strings.TrimSpace(raw), "/")
	for _, suf := range []string{"/chat/completions", "/completions", "/models"} {
		if strings.HasSuffix(strings.ToLower(s), suf) {
			s = strings.TrimRight(s[:len(s)-len(suf)], "/")
		}
	}
	return s
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.Trim(strings.TrimSpace(host), "[]"))
	if h == "localhost" || h == "127.0.0.1" || h == "::1" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func isBlockedMetadataHost(host string) bool {
	h := strings.ToLower(strings.Trim(strings.TrimSpace(host), "[]"))
	if h == "metadata.google.internal" || h == "metadata" || strings.HasSuffix(h, ".internal") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return true
		}
	}
	return strings.HasPrefix(h, "169.254.")
}

// ValidateCustomProviderURL enforces HTTPS on remote endpoints while permitting http:// on localhost/127.0.0.1
// for local servers (LM Studio, Jan, vLLM) and blocking cloud metadata SSRF hosts.
func ValidateCustomProviderURL(raw string) (string, error) {
	cleaned := normalizeOpenAICompatBase(raw)
	if cleaned == "" {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Custom AI server address cannot be empty.", "Enter an https:// API address (or http://127.0.0.1:... for local AI servers).", false)
	}
	u, err := url.Parse(cleaned)
	if err != nil || u == nil || u.Host == "" {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Custom AI server address is not a valid URL.", "Example: https://api.groq.com/openai/v1 or http://127.0.0.1:1234/v1", false)
	}
	if u.User != nil {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Do not put passwords or tokens inside the server address.", "Save your API key in the encrypted API Key field instead.", false)
	}
	scheme := strings.ToLower(u.Scheme)
	host := u.Hostname()
	if isBlockedMetadataHost(host) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "That server address is blocked for security.", "Use a public https:// AI provider URL or a local server on 127.0.0.1 / localhost.", false)
	}
	switch scheme {
	case "https":
		return cleaned, nil
	case "http":
		if isLoopbackHost(host) {
			return cleaned, nil
		}
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Online custom AI providers must use HTTPS.", "Change http:// to https:// so your API key stays encrypted in transit (http:// is allowed only for localhost / 127.0.0.1).", false)
	default:
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Custom AI server address must start with https:// (or http://localhost).", "", false)
	}
}

func (e *Engine) resolveCustomProviderConfig(overrideModel string) (baseURL, apiKey, model string, err error) {
	if e.secrets == nil {
		return "", "", "", errProviderNotConfigured
	}
	rawURL, okURL, uErr := e.secrets.GetSecret("custom_url")
	if uErr != nil || !okURL || strings.TrimSpace(rawURL) == "" {
		return "", "", "", errProviderNotConfigured
	}
	validURL, vErr := ValidateCustomProviderURL(rawURL)
	if vErr != nil {
		return "", "", "", vErr
	}
	key, _, _ := e.secrets.GetSecret("custom_key")
	key = strings.TrimSpace(key)
	// Require API key for remote HTTPS endpoints; allow keyless for local loopback servers (LM Studio / Jan / vLLM).
	if parsed, pErr := url.Parse(validURL); pErr == nil && !isLoopbackHost(parsed.Hostname()) && key == "" {
		return "", "", "", errProviderNotConfigured
	}
	m := strings.TrimSpace(overrideModel)
	if m == "" {
		if savedModel, okM, _ := e.secrets.GetSecret("custom_model"); okM && strings.TrimSpace(savedModel) != "" {
			m = strings.TrimSpace(savedModel)
		}
	}
	return validURL, key, m, nil
}

func sanitizeURLForDisplay(rawURL string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u == nil {
		return ipc.RedactString(trimmed)
	}
	if u.User != nil {
		u.User = nil
	}
	return u.String()
}

func scrubProviderSecrets(msg, apiKey, rawURL string) string {
	out := msg
	if k := strings.TrimSpace(apiKey); k != "" {
		out = strings.ReplaceAll(out, k, ipc.RedactedPlaceholder)
	}
	if trimmedURL := strings.TrimSpace(rawURL); trimmedURL != "" {
		if u, err := url.Parse(trimmedURL); err == nil && u != nil && u.User != nil {
			userInfo := u.User.String()
			if userInfo != "" {
				out = strings.ReplaceAll(out, userInfo+"@", ipc.RedactedPlaceholder+"@")
				out = strings.ReplaceAll(out, userInfo, ipc.RedactedPlaceholder)
			}
			if pw, hasPw := u.User.Password(); hasPw && pw != "" {
				out = strings.ReplaceAll(out, pw, ipc.RedactedPlaceholder)
				if enc := url.QueryEscape(pw); enc != "" && enc != pw {
					out = strings.ReplaceAll(out, enc, ipc.RedactedPlaceholder)
				}
			}
			if un := u.User.Username(); un != "" {
				out = strings.ReplaceAll(out, un+":", ipc.RedactedPlaceholder+":")
			}
		}
	}
	return ipc.RedactString(out)
}

func isNonChatModelID(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return true
	}
	for _, frag := range []string{
		"embed", "bge-", "e5-", "snowflake-arctic-embed",
		"whisper", "tts", "dall-e", "gpt-image", "imagen",
		"moderation", "transcribe", "realtime", "gpt-audio",
		"gpt-live", "grok-voice", "grok-2-image", "veo",
		"babbage", "davinci", "rerank", "omni-moderation",
		"text-embedding", "aqa", "learnlm",
	} {
		if strings.Contains(lower, frag) {
			return true
		}
	}
	return false
}

func pickFirstChatModel(models []string) string {
	for _, m := range models {
		if !isNonChatModelID(m) {
			return m
		}
	}
	return ""
}

func isOpenAIReasoningModel(model string) bool {
	lower := strings.ToLower(strings.TrimSpace(model))
	for _, prefix := range []string{"o1", "o3", "o4", "gpt-5", "gpt-6"} {
		if lower == prefix || strings.HasPrefix(lower, prefix+"-") || strings.HasPrefix(lower, prefix+".") {
			return true
		}
	}
	return false
}

func isGeminiThinkingModel(model string) bool {
	lower := strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(lower, "gemini-helium") ||
		strings.HasPrefix(lower, "gemini-4") ||
		strings.HasPrefix(lower, "gemini-3.") ||
		strings.HasPrefix(lower, "gemini-3-")
}

func isAnthropicModernModel(model string) bool {
	lower := strings.ToLower(strings.TrimSpace(model))
	return strings.Contains(lower, "-5-") ||
		strings.Contains(lower, "-5.") ||
		strings.HasPrefix(lower, "claude-5") ||
		strings.Contains(lower, "fable")
}

func isXAIReasoningModel(model string) bool {
	lower := strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(lower, "grok-4") || strings.Contains(lower, "mini")
}

func isMistralReasoningModel(model string) bool {
	lower := strings.ToLower(strings.TrimSpace(model))
	return strings.Contains(lower, "mistral-small") ||
		strings.Contains(lower, "mistral-medium") ||
		strings.Contains(lower, "mistral-large") ||
		strings.Contains(lower, "magistral") ||
		strings.Contains(lower, "devstral")
}

// DiscoverOllamaModels queries GET <ollama_url>/api/tags to discover locally installed Ollama models.
func (e *Engine) DiscoverOllamaModels(ctx context.Context) OllamaModelsResponse {
	base := e.resolveOllamaURL()
	safeBase := sanitizeURLForDisplay(base)
	reqCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, base+"/api/tags", nil)
	if err != nil {
		return OllamaModelsResponse{URL: safeBase, Reachable: false, Models: []string{}, Message: scrubProviderSecrets(err.Error(), "", base)}
	}
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return OllamaModelsResponse{
			URL:       safeBase,
			Reachable: false,
			Models:    []string{},
			Message:   "Offline AI (Ollama) is not running on this PC right now. Start Ollama or choose another AI service.",
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return OllamaModelsResponse{
			URL:       safeBase,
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
		return OllamaModelsResponse{URL: safeBase, Reachable: true, Models: []string{}, Message: "Connected to Ollama, could not decode tags list."}
	}
	names := make([]string, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		if n := strings.TrimSpace(m.Name); n != "" && !isNonChatModelID(n) {
			names = append(names, n)
		}
	}
	msg := fmt.Sprintf("Found %d offline AI model(s).", len(names))
	if len(names) == 0 {
		msg = "Ollama is running, but no chat models are installed yet."
	}
	return OllamaModelsResponse{
		URL:       safeBase,
		Reachable: true,
		Models:    names,
		Message:   msg,
	}
}

func mergeModelsWithCurated(curated, discovered []string) []string {
	seen := make(map[string]bool, len(curated)+len(discovered))
	out := make([]string, 0, len(curated)+len(discovered))
	for _, m := range curated {
		m = strings.TrimSpace(m)
		if m != "" && !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	for _, m := range discovered {
		m = strings.TrimSpace(m)
		if m != "" && !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	return out
}

func (e *Engine) fetchOpenAICompatModels(ctx context.Context, modelsURL, apiKey string, extraHeaders map[string]string) ([]string, int, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, 0, errors.New(scrubProviderSecrets(err.Error(), apiKey, modelsURL))
	}
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, 0, errors.New(scrubProviderSecrets(err.Error(), apiKey, modelsURL))
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if readErr != nil {
		return nil, resp.StatusCode, errors.New(scrubProviderSecrets(readErr.Error(), apiKey, modelsURL))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, resp.StatusCode, errors.New("invalid JSON models response")
	}
	out := make([]string, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		id := strings.TrimSpace(item.ID)
		if id != "" && !isNonChatModelID(id) {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	if len(out) > 120 {
		out = out[:120]
	}
	return out, resp.StatusCode, nil
}

func (e *Engine) fetchGeminiModels(ctx context.Context, apiKey string) ([]string, int, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	modelsURL := fmt.Sprintf("%s/v1beta/models?pageSize=100", strings.TrimRight(e.endpoints.GeminiBaseURL, "/"))
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, 0, errors.New(scrubProviderSecrets(err.Error(), apiKey, modelsURL))
	}
	req.Header.Set("x-goog-api-key", apiKey)
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, 0, errors.New(scrubProviderSecrets(err.Error(), apiKey, modelsURL))
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if readErr != nil {
		return nil, resp.StatusCode, errors.New(scrubProviderSecrets(readErr.Error(), apiKey, modelsURL))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Models []struct {
			Name                       string   `json:"name"`
			SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, resp.StatusCode, errors.New("invalid JSON models response")
	}
	out := make([]string, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		id := strings.TrimPrefix(strings.TrimSpace(m.Name), "models/")
		if id == "" || isNonChatModelID(id) {
			continue
		}
		if len(m.SupportedGenerationMethods) > 0 {
			canGen := false
			for _, meth := range m.SupportedGenerationMethods {
				if meth == "generateContent" {
					canGen = true
					break
				}
			}
			if !canGen {
				continue
			}
		}
		out = append(out, id)
	}
	sort.Strings(out)
	return out, resp.StatusCode, nil
}

func (e *Engine) fetchAnthropicModels(ctx context.Context, apiKey string) ([]string, int, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	modelsURL := fmt.Sprintf("%s/v1/models", strings.TrimRight(e.endpoints.AnthropicBaseURL, "/"))
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, 0, errors.New(scrubProviderSecrets(err.Error(), apiKey, modelsURL))
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", AnthropicAPIVersion)
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, 0, errors.New(scrubProviderSecrets(err.Error(), apiKey, modelsURL))
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if readErr != nil {
		return nil, resp.StatusCode, errors.New(scrubProviderSecrets(readErr.Error(), apiKey, modelsURL))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, resp.StatusCode, errors.New("invalid JSON models response")
	}
	out := make([]string, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		if id := strings.TrimSpace(item.ID); id != "" && !isNonChatModelID(id) {
			out = append(out, id)
		}
	}
	return out, resp.StatusCode, nil
}

// DiscoverModels returns live active models from any supported provider's official /models endpoint,
// combined with Press2App's verified curated defaults so models never go stale.
func (e *Engine) DiscoverModels(ctx context.Context, rawProvider string) DiscoverModelsResponse {
	provider := normalizeProviderName(rawProvider)
	curated := CuratedModelsFor(provider)
	defModel := defaultModelFor(provider)

	switch provider {
	case "ollama":
		disc := e.DiscoverOllamaModels(ctx)
		chosen := defModel
		if picked := pickFirstChatModel(disc.Models); picked != "" {
			chosen = picked
		}
		return DiscoverModelsResponse{
			Provider:      "ollama",
			URL:           disc.URL,
			DefaultModel:  chosen,
			Reachable:     disc.Reachable,
			Configured:    true,
			Models:        disc.Models,
			CuratedModels: curated,
			Message:       disc.Message,
		}

	case "lmstudio":
		base := e.resolveLMStudioURL()
		safeBase := sanitizeURLForDisplay(base)
		models, status, err := e.fetchOpenAICompatModels(ctx, base+"/models", "lm-studio", nil)
		if err != nil {
			msg := "LM Studio local server is not running right now. Open LM Studio → Developer → Start Server (localhost:1234)."
			if status > 0 {
				msg = fmt.Sprintf("LM Studio returned HTTP %d.", status)
			}
			return DiscoverModelsResponse{
				Provider:     "lmstudio",
				URL:          safeBase,
				DefaultModel: defModel,
				Reachable:    false,
				Configured:   true,
				Models:       []string{},
				Message:      msg,
			}
		}
		chosen := defModel
		if picked := pickFirstChatModel(models); picked != "" {
			chosen = picked
		}
		msg := fmt.Sprintf("Found %d loaded LM Studio model(s).", len(models))
		if len(models) == 0 {
			msg = "LM Studio is running, but no model is loaded yet."
		}
		return DiscoverModelsResponse{
			Provider:     "lmstudio",
			URL:          safeBase,
			DefaultModel: chosen,
			Reachable:    true,
			Configured:   true,
			Models:       models,
			Message:      msg,
		}

	case "custom":
		baseURL, key, savedModel, err := e.resolveCustomProviderConfig("")
		if err != nil {
			return DiscoverModelsResponse{
				Provider:     "custom",
				DefaultModel: savedModel,
				Reachable:    false,
				Configured:   false,
				Models:       []string{},
				Message:      "Save your Custom AI server address first to discover models.",
			}
		}
		safeBase := sanitizeURLForDisplay(baseURL)
		models, status, fErr := e.fetchOpenAICompatModels(ctx, baseURL+"/models", key, nil)
		if fErr != nil {
			msg := fmt.Sprintf("Could not auto-list models from custom server (%s). You can still type your Model ID directly.", fErr.Error())
			if status == 401 || status == 403 {
				msg = "Your Custom AI API key was not accepted."
			}
			outList := []string{}
			if savedModel != "" {
				outList = []string{savedModel}
			}
			return DiscoverModelsResponse{
				Provider:     "custom",
				URL:          safeBase,
				DefaultModel: savedModel,
				Reachable:    false,
				Configured:   true,
				Models:       outList,
				Message:      msg,
			}
		}
		chosen := savedModel
		if chosen == "" && len(models) > 0 {
			chosen = models[0]
		}
		list := models
		if savedModel != "" {
			list = mergeModelsWithCurated([]string{savedModel}, models)
		}
		return DiscoverModelsResponse{
			Provider:     "custom",
			URL:          safeBase,
			DefaultModel: chosen,
			Reachable:    true,
			Configured:   true,
			Models:       list,
			Message:      fmt.Sprintf("Loaded %d model(s) from custom server.", len(models)),
		}
	}

	// Cloud providers (gemini, openai, anthropic, openrouter, deepseek, xai, mistral, qwen)
	apiKey, ok, err := e.readProviderKey(provider)
	if err != nil || !ok || strings.TrimSpace(apiKey) == "" {
		return DiscoverModelsResponse{
			Provider:      provider,
			DefaultModel:  defModel,
			Reachable:     false,
			Configured:    false,
			Models:        curated,
			CuratedModels: curated,
			Message:       fmt.Sprintf("Save your %s API key to fetch live models from your account.", friendlyProviderTitle(provider)),
		}
	}

	var (
		liveModels []string
		status     int
		fetchErr   error
		displayURL string
	)
	switch provider {
	case "gemini":
		displayURL = sanitizeURLForDisplay(e.endpoints.GeminiBaseURL)
		liveModels, status, fetchErr = e.fetchGeminiModels(ctx, apiKey)
	case "anthropic":
		displayURL = sanitizeURLForDisplay(e.endpoints.AnthropicBaseURL)
		liveModels, status, fetchErr = e.fetchAnthropicModels(ctx, apiKey)
	case "openai":
		base := e.resolveOpenAIBaseURL()
		displayURL = sanitizeURLForDisplay(base)
		liveModels, status, fetchErr = e.fetchOpenAICompatModels(ctx, base+"/models", apiKey, nil)
	case "openrouter":
		base := strings.TrimRight(e.endpoints.OpenRouterBaseURL, "/")
		displayURL = sanitizeURLForDisplay(base)
		liveModels, status, fetchErr = e.fetchOpenAICompatModels(ctx, base+"/models", apiKey, map[string]string{
			"HTTP-Referer": OpenRouterReferer,
			"X-Title":      OpenRouterTitle,
		})
	case "deepseek":
		base := strings.TrimRight(e.endpoints.DeepSeekBaseURL, "/")
		displayURL = sanitizeURLForDisplay(base)
		liveModels, status, fetchErr = e.fetchOpenAICompatModels(ctx, base+"/models", apiKey, nil)
	case "xai":
		base := strings.TrimRight(e.endpoints.XAIBaseURL, "/")
		displayURL = sanitizeURLForDisplay(base)
		liveModels, status, fetchErr = e.fetchOpenAICompatModels(ctx, base+"/models", apiKey, nil)
	case "mistral":
		base := strings.TrimRight(e.endpoints.MistralBaseURL, "/")
		displayURL = sanitizeURLForDisplay(base)
		liveModels, status, fetchErr = e.fetchOpenAICompatModels(ctx, base+"/models", apiKey, nil)
	case "qwen":
		base := e.resolveQwenBaseURL()
		displayURL = sanitizeURLForDisplay(base)
		liveModels, status, fetchErr = e.fetchOpenAICompatModels(ctx, base+"/models", apiKey, nil)
	}

	if fetchErr != nil {
		msg := fmt.Sprintf("Could not fetch live models for %s (%s).", friendlyProviderTitle(provider), fetchErr.Error())
		if status == 401 || status == 403 {
			msg = fmt.Sprintf("Your %s API key was not accepted. Please double-check your saved key.", friendlyProviderTitle(provider))
		}
		return DiscoverModelsResponse{
			Provider:      provider,
			URL:           displayURL,
			DefaultModel:  defModel,
			Reachable:     false,
			Configured:    true,
			Models:        curated,
			CuratedModels: curated,
			Message:       msg,
		}
	}

	merged := mergeModelsWithCurated(curated, liveModels)
	return DiscoverModelsResponse{
		Provider:      provider,
		URL:           displayURL,
		DefaultModel:  defModel,
		Reachable:     true,
		Configured:    true,
		Models:        merged,
		CuratedModels: curated,
		Message:       fmt.Sprintf("Loaded %d active model(s) from %s.", len(liveModels), friendlyProviderTitle(provider)),
	}
}

// TestConnection tests live connectivity for any of the 11 providers using DPAPI-stored secrets.
func (e *Engine) TestConnection(ctx context.Context, req TestConnectionRequest) TestConnectionResponse {
	provider := normalizeProviderName(req.Provider)
	started := time.Now()
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = defaultModelFor(provider)
	}

	if provider == "ollama" || provider == "lmstudio" || provider == "custom" {
		disc := e.DiscoverModels(ctx, provider)
		chosen := model
		if chosen == "" || chosen == DefaultOllamaModel || chosen == DefaultLMStudioModel {
			if disc.DefaultModel != "" {
				chosen = disc.DefaultModel
			}
		}
		return TestConnectionResponse{
			Provider:   provider,
			OK:         disc.Reachable,
			Model:      chosen,
			Models:     disc.Models,
			LatencyMS:  time.Since(started).Milliseconds(),
			Message:    disc.Message,
			Configured: disc.Configured,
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
			Message:    fmt.Sprintf("No %s API key saved yet. Add your key first.", friendlyProviderTitle(provider)),
		}
	}

	// For Gemini with a specific model, verify both auth & model endpoint directly; also return live models!
	if provider == "gemini" {
		safeModel, mErr := safeGeminiModelSegment(model)
		if mErr != nil {
			return TestConnectionResponse{Provider: provider, OK: false, Configured: true, Message: mErr.Error()}
		}
		reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		targetURL := fmt.Sprintf("%s/v1beta/models/%s", strings.TrimRight(e.endpoints.GeminiBaseURL, "/"), safeModel)
		httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
		if err != nil {
			return TestConnectionResponse{Provider: provider, OK: false, Configured: true, Message: scrubProviderSecrets(err.Error(), apiKey, "")}
		}
		httpReq.Header.Set("x-goog-api-key", apiKey)
		resp, err := e.httpClient.Do(httpReq)
		if err != nil {
			return TestConnectionResponse{
				Provider:   provider,
				OK:         false,
				Configured: true,
				LatencyMS:  time.Since(started).Milliseconds(),
				Message:    fmt.Sprintf("Connection failed: %s", scrubProviderSecrets(err.Error(), apiKey, "")),
			}
		}
		defer resp.Body.Close()
		latency := time.Since(started).Milliseconds()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
			var parsed map[string]any
			if readErr != nil || len(bytes.TrimSpace(body)) == 0 || json.Unmarshal(body, &parsed) != nil {
				return TestConnectionResponse{
					Provider:   provider,
					OK:         false,
					Model:      model,
					LatencyMS:  latency,
					Configured: true,
					Message:    fmt.Sprintf("Google Gemini returned HTTP %d with invalid or truncated JSON response.", resp.StatusCode),
				}
			}
			return TestConnectionResponse{
				Provider:   provider,
				OK:         true,
				Model:      model,
				Models:     CuratedModelsFor("gemini"),
				LatencyMS:  latency,
				Configured: true,
				Message:    fmt.Sprintf("Connected to Google Gemini (%s) in %d ms.", model, latency),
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
				Message:    "Your Google Gemini API key was not accepted. Please double-check your saved API key.",
			}
		}
		return TestConnectionResponse{
			Provider:   provider,
			OK:         false,
			Model:      model,
			LatencyMS:  latency,
			Configured: true,
			Message:    fmt.Sprintf("Google Gemini returned HTTP %d.", resp.StatusCode),
		}
	}

	// All other cloud providers (OpenAI, Anthropic, OpenRouter, DeepSeek, xAI, Mistral, Qwen): live /models check!
	disc := e.DiscoverModels(ctx, provider)
	latency := time.Since(started).Milliseconds()
	if !disc.Reachable {
		return TestConnectionResponse{
			Provider:   provider,
			OK:         false,
			Model:      model,
			Models:     disc.Models,
			LatencyMS:  latency,
			Configured: true,
			Message:    disc.Message,
		}
	}
	return TestConnectionResponse{
		Provider:   provider,
		OK:         true,
		Model:      model,
		Models:     disc.Models,
		LatencyMS:  latency,
		Configured: true,
		Message:    fmt.Sprintf("Connected to %s (%s) in %d ms.", friendlyProviderTitle(provider), model, latency),
	}
}

func (e *Engine) callProvider(ctx context.Context, provider, model, reasoningEffort, systemPrompt, userPrompt string) (string, string, error) {
	provider = normalizeProviderName(provider)
	effort := normalizeReasoningEffort(reasoningEffort)
	if strings.TrimSpace(model) == "" {
		model = defaultModelFor(provider)
	}

	switch provider {
	case "gemini":
		key, ok, err := e.readProviderKey("gemini")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callGemini(ctx, key, model, effort, systemPrompt, userPrompt)
		return text, model, err

	case "anthropic":
		key, ok, err := e.readProviderKey("anthropic")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callAnthropic(ctx, key, model, effort, systemPrompt, userPrompt)
		return text, model, err

	case "ollama":
		if strings.TrimSpace(model) == "" || model == DefaultOllamaModel {
			disc := e.DiscoverOllamaModels(ctx)
			if !disc.Reachable {
				return "", model, errProviderNotConfigured
			}
			if model == DefaultOllamaModel {
				if picked := pickFirstChatModel(disc.Models); picked != "" {
					model = picked
				}
			}
		}
		text, err := e.callOllama(ctx, model, systemPrompt, userPrompt)
		return text, model, err

	case "lmstudio":
		base := e.resolveLMStudioURL()
		if strings.TrimSpace(model) == "" || model == DefaultLMStudioModel {
			disc := e.DiscoverModels(ctx, "lmstudio")
			if !disc.Reachable {
				return "", model, errProviderNotConfigured
			}
			if picked := pickFirstChatModel(disc.Models); picked != "" {
				model = picked
			}
		}
		text, err := e.callOpenAICompat(ctx, "lmstudio", base, "lm-studio", model, effort, nil, systemPrompt, userPrompt)
		return text, model, err

	case "custom":
		base, key, resolvedModel, err := e.resolveCustomProviderConfig(model)
		if err != nil {
			return "", model, err
		}
		if resolvedModel == "" {
			disc := e.DiscoverModels(ctx, "custom")
			if len(disc.Models) > 0 {
				resolvedModel = disc.Models[0]
			} else {
				return "", "", ipc.NewError(ipc.CodeInvalidArgument, "Custom AI Provider requires a Model Name.", "Enter the model ID (e.g. llama-3.3-70b-versatile) in Settings or AI Helper.", false)
			}
		}
		text, err := e.callOpenAICompat(ctx, "custom", base, key, resolvedModel, effort, nil, systemPrompt, userPrompt)
		return text, resolvedModel, err

	case "openai":
		key, ok, err := e.readProviderKey("openai")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callOpenAICompat(ctx, "openai", e.resolveOpenAIBaseURL(), key, model, effort, nil, systemPrompt, userPrompt)
		return text, model, err

	case "openrouter":
		key, ok, err := e.readProviderKey("openrouter")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		headers := map[string]string{
			"HTTP-Referer": OpenRouterReferer,
			"X-Title":      OpenRouterTitle,
		}
		text, err := e.callOpenAICompat(ctx, "openrouter", strings.TrimRight(e.endpoints.OpenRouterBaseURL, "/"), key, model, effort, headers, systemPrompt, userPrompt)
		return text, model, err

	case "deepseek":
		key, ok, err := e.readProviderKey("deepseek")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		base := strings.TrimRight(e.endpoints.DeepSeekBaseURL, "/")
		if !strings.HasSuffix(base, "/v1") {
			base += "/v1"
		}
		text, err := e.callOpenAICompat(ctx, "deepseek", base, key, model, effort, nil, systemPrompt, userPrompt)
		return text, model, err

	case "xai":
		key, ok, err := e.readProviderKey("xai")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callOpenAICompat(ctx, "xai", strings.TrimRight(e.endpoints.XAIBaseURL, "/"), key, model, effort, nil, systemPrompt, userPrompt)
		return text, model, err

	case "mistral":
		key, ok, err := e.readProviderKey("mistral")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callOpenAICompat(ctx, "mistral", strings.TrimRight(e.endpoints.MistralBaseURL, "/"), key, model, effort, nil, systemPrompt, userPrompt)
		return text, model, err

	case "qwen":
		key, ok, err := e.readProviderKey("qwen")
		if err != nil || !ok {
			return "", model, errProviderNotConfigured
		}
		text, err := e.callOpenAICompat(ctx, "qwen", e.resolveQwenBaseURL(), key, model, effort, nil, systemPrompt, userPrompt)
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

func (e *Engine) callGemini(ctx context.Context, apiKey, model, effort, systemPrompt, userPrompt string) (string, error) {
	safeModel, err := safeGeminiModelSegment(model)
	if err != nil {
		return "", err
	}
	targetURL := fmt.Sprintf("%s/v1beta/models/%s:generateContent", strings.TrimRight(e.endpoints.GeminiBaseURL, "/"), safeModel)

	genConfig := map[string]any{
		"responseMimeType": "application/json",
	}
	if isGeminiThinkingModel(model) {
		// Official Gemini 4 / Helium docs: omit temperature; control reasoning depth via thinkingConfig.thinkingLevel.
		level := strings.ToUpper(effort)
		if level == "MINIMAL" && !strings.HasPrefix(strings.ToLower(model), "gemini-helium") {
			level = "LOW"
		}
		genConfig["thinkingConfig"] = map[string]any{
			"thinkingLevel": level,
		}
	} else {
		genConfig["temperature"] = 0.2
	}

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
		"generationConfig": genConfig,
	}
	raw, statusCode, err := e.doJSONPostWithStatus(ctx, targetURL, map[string]string{
		"Content-Type":   "application/json",
		"x-goog-api-key": apiKey,
	}, bodyObj, apiKey)
	if err != nil && statusCode == http.StatusBadRequest {
		// Graceful 1-shot fallback if a model variant rejects thinkingConfig.
		if _, hadThinking := genConfig["thinkingConfig"]; hadThinking {
			delete(genConfig, "thinkingConfig")
			raw, _, err = e.doJSONPostWithStatus(ctx, targetURL, map[string]string{
				"Content-Type":   "application/json",
				"x-goog-api-key": apiKey,
			}, bodyObj, apiKey)
		}
	}
	if err != nil {
		return "", err
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text    string `json:"text"`
					Thought bool   `json:"thought,omitempty"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decode gemini response: %w", err)
	}
	if len(parsed.Candidates) == 0 {
		return "", errors.New("gemini returned an empty response")
	}
	// Prefer non-thought text parts so internal reasoning never overwrites JSON payload.
	for _, part := range parsed.Candidates[0].Content.Parts {
		if !part.Thought && strings.TrimSpace(part.Text) != "" {
			return part.Text, nil
		}
	}
	for _, part := range parsed.Candidates[0].Content.Parts {
		if strings.TrimSpace(part.Text) != "" {
			return part.Text, nil
		}
	}
	return "", errors.New("gemini returned an empty response")
}

func (e *Engine) callOpenAICompat(
	ctx context.Context,
	provider, baseURL, apiKey, model, effort string,
	extraHeaders map[string]string,
	systemPrompt, userPrompt string,
) (string, error) {
	targetURL := strings.TrimRight(baseURL, "/") + "/chat/completions"

	buildBody := func(relaxed bool) map[string]any {
		body := map[string]any{
			"model": model,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": userPrompt},
			},
		}
		if !relaxed {
			body["response_format"] = map[string]string{"type": "json_object"}
		}

		switch provider {
		case "openai":
			if isOpenAIReasoningModel(model) {
				// Official GPT-6 / GPT-5 / o-series docs: omit temperature, use max_completion_tokens & reasoning_effort.
				body["max_completion_tokens"] = 4096
				if !relaxed {
					eff := effort
					if eff == "minimal" {
						eff = "low"
					}
					body["reasoning_effort"] = eff
				}
			} else if !relaxed {
				body["temperature"] = 0.2
			}

		case "openrouter":
			body["max_tokens"] = 4096
			if !relaxed {
				body["reasoning"] = map[string]any{"effort": effort}
			}

		case "deepseek":
			// Official DeepSeek V4 docs: thinking mode ignores temperature; reasoning_effort accepts low, high, max.
			body["max_tokens"] = 4096
			if !relaxed {
				dsEff := "low"
				if effort == "high" {
					dsEff = "high"
				}
				body["reasoning_effort"] = dsEff
			}

		case "xai":
			// Official xAI Grok 4 docs: grok-4.5/4.6/4.7 support reasoning_effort (low|medium|high|xhigh).
			if isXAIReasoningModel(model) {
				if !relaxed {
					eff := effort
					if eff == "minimal" {
						eff = "low"
					}
					body["reasoning_effort"] = eff
				}
			} else if !relaxed {
				body["temperature"] = 0.2
			}

		case "mistral":
			body["max_tokens"] = 4096
			if !relaxed {
				if isMistralReasoningModel(model) {
					eff := effort
					if eff == "minimal" {
						eff = "low"
					}
					body["reasoning_effort"] = eff
				} else {
					body["temperature"] = 0.2
				}
			}

		case "qwen":
			// Official Alibaba Cloud DashScope docs: set enable_thinking=false with json_object for reliable structured JSON,
			// unless user explicitly selected deep ("high") reasoning.
			body["max_tokens"] = 4096
			if !relaxed {
				body["enable_thinking"] = (effort == "high")
				if effort != "high" {
					body["temperature"] = 0.2
				}
			}

		default: // lmstudio, custom
			if !relaxed {
				body["temperature"] = 0.2
			}
		}
		return body
	}

	headers := map[string]string{
		"Content-Type": "application/json",
	}
	if strings.TrimSpace(apiKey) != "" {
		headers["Authorization"] = "Bearer " + apiKey
	}
	for k, v := range extraHeaders {
		headers[k] = v
	}

	raw, statusCode, err := e.doJSONPostWithStatus(ctx, targetURL, headers, buildBody(false), apiKey)
	if err != nil && statusCode == http.StatusBadRequest {
		// Automatic 1-shot compatibility fallback when an upstream/custom/local model rejects
		// optional parameters like response_format, reasoning_effort, or temperature.
		raw, _, err = e.doJSONPostWithStatus(ctx, targetURL, headers, buildBody(true), apiKey)
	}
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
		return "", fmt.Errorf("decode %s response: %w", provider, err)
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("%s returned an empty response", friendlyProviderTitle(provider))
	}
	return parsed.Choices[0].Message.Content, nil
}

func (e *Engine) callAnthropic(ctx context.Context, apiKey, model, effort, systemPrompt, userPrompt string) (string, error) {
	targetURL := fmt.Sprintf("%s/v1/messages", strings.TrimRight(e.endpoints.AnthropicBaseURL, "/"))
	bodyObj := map[string]any{
		"model":      model,
		"max_tokens": 4096,
		"system":     systemPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": userPrompt},
		},
	}
	if isAnthropicModernModel(model) {
		// Official Claude 5.6 docs: omit temperature/top_p/top_k completely; steer reasoning via output_config.effort.
		eff := effort
		if eff == "minimal" {
			eff = "low"
		}
		bodyObj["output_config"] = map[string]any{
			"effort": eff,
		}
	} else {
		bodyObj["temperature"] = 0.2
	}

	raw, statusCode, err := e.doJSONPostWithStatus(ctx, targetURL, map[string]string{
		"Content-Type":      "application/json",
		"x-api-key":         apiKey,
		"anthropic-version": AnthropicAPIVersion,
	}, bodyObj, apiKey)
	if err != nil && statusCode == http.StatusBadRequest {
		// Graceful 1-shot fallback if a Claude variant rejects output_config.effort.
		if _, hadOutCfg := bodyObj["output_config"]; hadOutCfg {
			delete(bodyObj, "output_config")
			raw, _, err = e.doJSONPostWithStatus(ctx, targetURL, map[string]string{
				"Content-Type":      "application/json",
				"x-api-key":         apiKey,
				"anthropic-version": AnthropicAPIVersion,
			}, bodyObj, apiKey)
		}
	}
	if err != nil {
		return "", err
	}
	var parsed struct {
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decode anthropic response: %w", err)
	}
	if parsed.StopReason == "schema_enforcement_failed" {
		return "", ipc.NewError(ipc.CodeInternalError, "Claude could not format the requested edit cleanly. Please try again.", "Try a simpler prompt or switch Reasoning Effort to Balanced.", true)
	}
	for _, c := range parsed.Content {
		if (c.Type == "" || c.Type == "text") && strings.TrimSpace(c.Text) != "" {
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
	}, bodyObj, "")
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

func (e *Engine) doJSONPost(ctx context.Context, targetURL string, headers map[string]string, payload any, apiKey string) ([]byte, error) {
	raw, _, err := e.doJSONPostWithStatus(ctx, targetURL, headers, payload, apiKey)
	return raw, err
}

func (e *Engine) doJSONPostWithStatus(ctx context.Context, targetURL string, headers map[string]string, payload any, apiKey string) ([]byte, int, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, 0, errors.New(scrubProviderSecrets(err.Error(), apiKey, targetURL))
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := e.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, 0, context.DeadlineExceeded
		}
		if errors.Is(err, context.Canceled) {
			return nil, 0, context.Canceled
		}
		return nil, 0, ipc.NewError(ipc.CodeNetworkError, "AI provider request failed: "+scrubProviderSecrets(err.Error(), apiKey, targetURL), "Check your internet connection or local AI server.", true)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, resp.StatusCode, errors.New(scrubProviderSecrets(err.Error(), apiKey, targetURL))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := fmt.Sprintf("The AI service returned an error (status %d).", resp.StatusCode)
		hint := "Check your saved API key and selected model, then try again."
		switch {
		case resp.StatusCode == 401 || resp.StatusCode == 403:
			msg = "Your AI API key was not accepted."
			hint = "Double-check your saved API key (and Region for Qwen) in Settings or AI Helper."
		case resp.StatusCode == 404:
			msg = "The selected AI model could not be found."
			hint = "Click Refresh Models or pick the default model for this AI service."
		case resp.StatusCode == 429:
			msg = "Your AI service rate limit or usage quota was reached."
			hint = "Wait a moment and try again, or check your AI account quota."
		case resp.StatusCode >= 500:
			msg = "The AI service is temporarily unavailable."
			hint = "Wait a moment and try again."
		}
		return nil, resp.StatusCode, ipc.NewError(
			ipc.CodeNetworkError,
			msg,
			hint,
			resp.StatusCode >= 500 || resp.StatusCode == 429,
		)
	}
	return respBytes, resp.StatusCode, nil
}
