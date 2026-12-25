//go:build windows

package supervisor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"golang.org/x/sys/windows"
)

var errVaultCorrupt = errors.New("corrupted or unreadable DPAPI vault")

const cryptProtectUIForbidden = 0x1

var (
	modCrypt32             = windows.NewLazySystemDLL("crypt32.dll")
	procCryptProtectData   = modCrypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = modCrypt32.NewProc("CryptUnprotectData")
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

// ProtectBytes encrypts plaintext bytes for the current Windows user via DPAPI (CryptProtectData).
func ProtectBytes(plain []byte) ([]byte, error) {
	if len(plain) == 0 {
		return nil, errors.New("cannot DPAPI-protect empty payload")
	}
	inBlob := dataBlob{cbData: uint32(len(plain)), pbData: &plain[0]}
	var outBlob dataBlob
	r1, _, err := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&inBlob)),
		0, 0, 0, 0,
		uintptr(cryptProtectUIForbidden),
		uintptr(unsafe.Pointer(&outBlob)),
	)
	if r1 == 0 {
		return nil, fmt.Errorf("CryptProtectData: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(outBlob.pbData)))

	cipher := unsafe.Slice(outBlob.pbData, outBlob.cbData)
	out := make([]byte, len(cipher))
	copy(out, cipher)
	return out, nil
}

// UnprotectBytes decrypts DPAPI ciphertext bytes for the current Windows user.
func UnprotectBytes(cipher []byte) ([]byte, error) {
	if len(cipher) == 0 {
		return nil, errors.New("cannot DPAPI-unprotect empty payload")
	}
	inBlob := dataBlob{cbData: uint32(len(cipher)), pbData: &cipher[0]}
	var outBlob dataBlob
	r1, _, err := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&inBlob)),
		0, 0, 0, 0,
		uintptr(cryptProtectUIForbidden),
		uintptr(unsafe.Pointer(&outBlob)),
	)
	if r1 == 0 {
		return nil, fmt.Errorf("CryptUnprotectData: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(outBlob.pbData)))

	plain := unsafe.Slice(outBlob.pbData, outBlob.cbData)
	out := make([]byte, len(plain))
	copy(out, plain)
	return out, nil
}

type vaultRecord struct {
	Value     string `json:"value"`
	UpdatedAt string `json:"updated_at"`
}

type vaultPayload struct {
	Keys map[string]vaultRecord `json:"keys"`
}

// SecretVault stores optional BYOK AI keys and local credentials strictly encrypted with Windows DPAPI.
type SecretVault struct {
	mu   sync.Mutex
	path string
}

// NewSecretVault creates a DPAPI-backed vault at path (<SLPRESS2APP_HOME>\secrets.dpapi).
func NewSecretVault(path string) *SecretVault {
	return &SecretVault{path: path}
}

var allowedProviders = map[string]bool{
	"gemini":       true,
	"openai":       true,
	"anthropic":    true,
	"openrouter":   true,
	"deepseek":     true,
	"xai":          true,
	"mistral":      true,
	"qwen":         true,
	"qwen_region":  true,
	"ollama_url":   true,
	"lmstudio_url": true,
	"custom_url":   true,
	"custom_key":   true,
	"custom_model": true,
	"expo_token":   true,
}

func normalizeProvider(p string) (string, error) {
	k := strings.ToLower(strings.TrimSpace(p))
	if allowedProviders[k] {
		return k, nil
	}
	// Allow per-app Android Release Keystore passwords in the DPAPI vault (never stored in git/logs).
	for _, pref := range []string{"android_keystore_store_pass:", "android_keystore_key_pass:"} {
		if strings.HasPrefix(k, pref) {
			slug := strings.TrimPrefix(k, pref)
			if err := config.ValidateSlug(slug); err == nil {
				return k, nil
			}
		}
	}
	return "", ipc.NewError(
		ipc.CodeInvalidArgument,
		fmt.Sprintf("Unsupported secret provider %q.", p),
		"Supported providers: gemini, openai, anthropic, openrouter, deepseek, xai, mistral, qwen, qwen_region, ollama_url, lmstudio_url, custom_url, custom_key, custom_model, expo_token, or android_keystore_*:<slug>.",
		false,
	)
}

func (v *SecretVault) loadLocked() (vaultPayload, error) {
	payload := vaultPayload{Keys: map[string]vaultRecord{}}
	raw, err := os.ReadFile(v.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return payload, nil
		}
		return payload, err
	}
	if len(raw) == 0 {
		return payload, fmt.Errorf("%w: empty vault file", errVaultCorrupt)
	}
	plain, err := UnprotectBytes(raw)
	if err != nil {
		return payload, fmt.Errorf("%w: decrypt vault: %v", errVaultCorrupt, err)
	}
	if err := json.Unmarshal(plain, &payload); err != nil {
		return payload, fmt.Errorf("%w: decode vault: %v", errVaultCorrupt, err)
	}
	if payload.Keys == nil {
		payload.Keys = map[string]vaultRecord{}
	}
	return payload, nil
}

func (v *SecretVault) saveLocked(payload vaultPayload) error {
	plain, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	cipher, err := ProtectBytes(plain)
	if err != nil {
		return fmt.Errorf("encrypt vault: %w", err)
	}
	return config.WriteFileAtomic(v.path, cipher, 0o600)
}

func (v *SecretVault) loadOrRecoverLocked() (vaultPayload, error) {
	payload, err := v.loadLocked()
	if err == nil {
		return payload, nil
	}
	if errors.Is(err, errVaultCorrupt) {
		qPath := config.QuarantineCorruptFile(v.path)
		fmt.Fprintf(os.Stderr, "Warning: quarantined unreadable secrets.dpapi to %s and initialized fresh DPAPI vault.\n", qPath)
		return vaultPayload{Keys: map[string]vaultRecord{}}, nil
	}
	return payload, err
}

// Set encrypts and stores a BYOK provider key via DPAPI. Refuses WooCommerce ck_/cs_ keys.
func (v *SecretVault) Set(provider, value string) error {
	norm, err := normalizeProvider(provider)
	if err != nil {
		return err
	}
	val := strings.TrimSpace(value)
	if val == "" {
		return ipc.NewError(ipc.CodeInvalidArgument, "Secret value cannot be empty.", "Provide an API key or delete the provider entry.", false)
	}
	if ipc.ContainsWooAdminSecret(val) {
		return ipc.NewError(ipc.CodeSecretRejected, "WooCommerce ck_/cs_ admin keys are not stored by Press2App.", "Press2App uses Store API without admin secrets.", false)
	}

	v.mu.Lock()
	defer v.mu.Unlock()
	payload, err := v.loadOrRecoverLocked()
	if err != nil {
		return err
	}
	payload.Keys[norm] = vaultRecord{
		Value:     val,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	return v.saveLocked(payload)
}

// Delete removes one provider entry from the DPAPI vault.
func (v *SecretVault) Delete(provider string) error {
	norm, err := normalizeProvider(provider)
	if err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	payload, err := v.loadOrRecoverLocked()
	if err != nil {
		return err
	}
	delete(payload.Keys, norm)
	return v.saveLocked(payload)
}

// GetSecret decrypts and returns one provider secret strictly for internal daemon use (e.g. internal/ai).
// NEVER expose the returned value over IPC, MCP, logs, or exported files.
func (v *SecretVault) GetSecret(provider string) (string, bool, error) {
	norm, err := normalizeProvider(provider)
	if err != nil {
		return "", false, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	payload, err := v.loadLocked()
	if err != nil {
		return "", false, err
	}
	rec, ok := payload.Keys[norm]
	if !ok || strings.TrimSpace(rec.Value) == "" {
		return "", false, nil
	}
	return rec.Value, true, nil
}

// Status returns masked configuration status (NEVER returns plaintext secrets!).
func (v *SecretVault) Status() (ipc.SecretStatusResult, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	providers := []string{
		"gemini",
		"openai",
		"anthropic",
		"openrouter",
		"deepseek",
		"xai",
		"mistral",
		"qwen",
		"qwen_region",
		"ollama_url",
		"lmstudio_url",
		"custom_url",
		"custom_key",
		"custom_model",
	}
	sort.Strings(providers)

	payload, err := v.loadLocked()
	if err != nil {
		if errors.Is(err, errVaultCorrupt) {
			entries := make([]ipc.SecretStatusEntry, 0, len(providers))
			for _, p := range providers {
				entries = append(entries, ipc.SecretStatusEntry{
					Provider:   p,
					Configured: false,
				})
			}
			return ipc.SecretStatusResult{
				EncryptedWithDPAPI: true,
				Providers:          entries,
				Corrupted:          true,
				Warning:            "secrets.dpapi is unreadable or was encrypted by another Windows user/PC. Saving or deleting a key will quarantine the old file and initialize a fresh DPAPI vault.",
			}, nil
		}
		return ipc.SecretStatusResult{}, err
	}
	entries := make([]ipc.SecretStatusEntry, 0, len(providers))
	for _, p := range providers {
		rec, ok := payload.Keys[p]
		masked := ""
		if ok && rec.Value != "" {
			masked = ipc.RedactedPlaceholder
		}
		entries = append(entries, ipc.SecretStatusEntry{
			Provider:   p,
			Configured: ok && rec.Value != "",
			Masked:     masked,
			UpdatedAt:  rec.UpdatedAt,
		})
	}
	return ipc.SecretStatusResult{
		EncryptedWithDPAPI: true,
		Providers:          entries,
	}, nil
}
