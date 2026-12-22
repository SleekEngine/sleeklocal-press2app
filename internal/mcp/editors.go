package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// EditorStatus describes detection and MCP connection state for one supported AI coding editor.
type EditorStatus struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Format      string `json:"format"` // "json" or "toml"
	ConfigPath  string `json:"config_path"`
	Detected    bool   `json:"detected"`
	Connected   bool   `json:"connected"`
	BackupPath  string `json:"backup_path,omitempty"`
	CommandPath string `json:"command_path,omitempty"`
}

// EditorConnectResult reports the outcome of a 1-click MCP Connect operation.
type EditorConnectResult struct {
	EditorID    string `json:"editor_id"`
	Name        string `json:"name"`
	ConfigPath  string `json:"config_path"`
	BackupPath  string `json:"backup_path,omitempty"`
	Connected   bool   `json:"connected"`
	CommandPath string `json:"command_path"`
	Message     string `json:"message"`
}

type editorSpec struct {
	id         string
	name       string
	format     string // "json" or "toml"
	rootKey    string // "mcpServers" or "servers"
	useVSCode  bool
	configPath func(homeDir, appDataDir string) string
	detectDirs func(homeDir, appDataDir string) []string
}

var supportedEditors = []editorSpec{
	{
		id:      "antigravity",
		name:    "Antigravity",
		format:  "json",
		rootKey: "mcpServers",
		configPath: func(home, _ string) string {
			return filepath.Join(home, ".gemini", "antigravity", "mcp_config.json")
		},
		detectDirs: func(home, _ string) []string {
			return []string{filepath.Join(home, ".gemini", "antigravity"), filepath.Join(home, ".gemini")}
		},
	},
	{
		id:      "claude-code",
		name:    "Claude Code",
		format:  "json",
		rootKey: "mcpServers",
		configPath: func(home, _ string) string {
			return filepath.Join(home, ".claude.json")
		},
		detectDirs: func(home, _ string) []string {
			return []string{filepath.Join(home, ".claude.json"), filepath.Join(home, ".claude")}
		},
	},
	{
		id:      "claude-desktop",
		name:    "Claude Desktop",
		format:  "json",
		rootKey: "mcpServers",
		configPath: func(_, appData string) string {
			return filepath.Join(appData, "Claude", "claude_desktop_config.json")
		},
		detectDirs: func(_, appData string) []string {
			return []string{filepath.Join(appData, "Claude")}
		},
	},
	{
		id:      "cursor",
		name:    "Cursor",
		format:  "json",
		rootKey: "mcpServers",
		configPath: func(home, _ string) string {
			return filepath.Join(home, ".cursor", "mcp.json")
		},
		detectDirs: func(home, _ string) []string {
			return []string{filepath.Join(home, ".cursor")}
		},
	},
	{
		id:        "vscode",
		name:      "VS Code",
		format:    "json",
		rootKey:   "servers",
		useVSCode: true,
		configPath: func(_, appData string) string {
			return filepath.Join(appData, "Code", "User", "mcp.json")
		},
		detectDirs: func(_, appData string) []string {
			return []string{filepath.Join(appData, "Code", "User"), filepath.Join(appData, "Code")}
		},
	},
	{
		id:      "windsurf",
		name:    "Windsurf",
		format:  "json",
		rootKey: "mcpServers",
		configPath: func(home, _ string) string {
			return filepath.Join(home, ".codeium", "windsurf", "mcp_config.json")
		},
		detectDirs: func(home, _ string) []string {
			return []string{filepath.Join(home, ".codeium", "windsurf"), filepath.Join(home, ".codeium")}
		},
	},
	{
		id:      "kiro",
		name:    "Kiro",
		format:  "json",
		rootKey: "mcpServers",
		configPath: func(home, _ string) string {
			return filepath.Join(home, ".kiro", "settings", "mcp.json")
		},
		detectDirs: func(home, _ string) []string {
			return []string{filepath.Join(home, ".kiro", "settings"), filepath.Join(home, ".kiro")}
		},
	},
	{
		id:     "codex",
		name:   "Codex",
		format: "toml",
		configPath: func(home, _ string) string {
			return filepath.Join(home, ".codex", "config.toml")
		},
		detectDirs: func(home, _ string) []string {
			return []string{filepath.Join(home, ".codex")}
		},
	},
	{
		id:      "gemini-cli",
		name:    "Gemini CLI",
		format:  "json",
		rootKey: "mcpServers",
		configPath: func(home, _ string) string {
			return filepath.Join(home, ".gemini", "settings.json")
		},
		detectDirs: func(home, _ string) []string {
			return []string{filepath.Join(home, ".gemini", "settings.json"), filepath.Join(home, ".gemini")}
		},
	},
}

// ResolveCLIPath returns the best executable path for slpress2app to embed in MCP editor configs.
func ResolveCLIPath() string {
	if self, err := os.Executable(); err == nil {
		cand := filepath.Join(filepath.Dir(self), "slpress2app.exe")
		if fi, stErr := os.Stat(cand); stErr == nil && !fi.IsDir() {
			return cand
		}
	}
	if p, err := exec.LookPath("slpress2app"); err == nil {
		return p
	}
	return "slpress2app"
}

func resolveUserDirs(homeOverride, appDataOverride string) (string, string) {
	home := strings.TrimSpace(homeOverride)
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	appData := strings.TrimSpace(appDataOverride)
	if appData == "" {
		appData = os.Getenv("APPDATA")
		if appData == "" {
			appData, _ = os.UserConfigDir()
		}
	}
	return home, appData
}

// DetectEditors inspects all 9 supported AI coding editors without modifying any files.
func DetectEditors(homeOverride, appDataOverride string) []EditorStatus {
	home, appData := resolveUserDirs(homeOverride, appDataOverride)
	out := make([]EditorStatus, 0, len(supportedEditors))
	for _, spec := range supportedEditors {
		cfgPath := spec.configPath(home, appData)
		detected := false
		for _, p := range spec.detectDirs(home, appData) {
			if _, err := os.Stat(p); err == nil {
				detected = true
				break
			}
		}
		connected, cmdPath := isEditorConnected(spec, cfgPath)
		bakPath := cfgPath + ".bak"
		if _, err := os.Stat(bakPath); err != nil {
			bakPath = ""
		}
		out = append(out, EditorStatus{
			ID:          spec.id,
			Name:        spec.name,
			Format:      spec.format,
			ConfigPath:  cfgPath,
			Detected:    detected,
			Connected:   connected,
			BackupPath:  bakPath,
			CommandPath: cmdPath,
		})
	}
	return out
}

// ConnectEditor safely backs up any existing config to <config>.bak and registers sleeklocal-press2app stdio MCP.
func ConnectEditor(editorID, commandPath, homeOverride, appDataOverride string) (EditorConnectResult, error) {
	id := strings.ToLower(strings.TrimSpace(editorID))
	var spec *editorSpec
	for i := range supportedEditors {
		if supportedEditors[i].id == id {
			spec = &supportedEditors[i]
			break
		}
	}
	if spec == nil {
		return EditorConnectResult{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Unsupported AI editor %q.", editorID),
			"Supported editors: antigravity, claude-code, claude-desktop, cursor, vscode, windsurf, kiro, codex, gemini-cli.",
			false,
		)
	}

	if strings.TrimSpace(commandPath) == "" {
		commandPath = ResolveCLIPath()
	}
	home, appData := resolveUserDirs(homeOverride, appDataOverride)
	cfgPath := spec.configPath(home, appData)

	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err != nil {
		return EditorConnectResult{}, fmt.Errorf("create editor config dir: %w", err)
	}

	var backupPath string
	if origBytes, err := os.ReadFile(cfgPath); err == nil {
		backupPath = cfgPath + ".bak"
		// Preserve pristine first.bak backup on repeat Connect clicks!
		if _, statErr := os.Stat(backupPath); errors.Is(statErr, os.ErrNotExist) {
			if bErr := os.WriteFile(backupPath, origBytes, 0o600); bErr != nil {
				return EditorConnectResult{}, fmt.Errorf("create backup %s: %w", backupPath, bErr)
			}
		}
	}

	if spec.format == "toml" {
		if err := writeCodexTOML(cfgPath, commandPath); err != nil {
			return EditorConnectResult{}, err
		}
	} else {
		if err := writeEditorJSON(cfgPath, spec.rootKey, spec.useVSCode, commandPath); err != nil {
			return EditorConnectResult{}, err
		}
	}

	return EditorConnectResult{
		EditorID:    spec.id,
		Name:        spec.name,
		ConfigPath:  cfgPath,
		BackupPath:  backupPath,
		Connected:   true,
		CommandPath: commandPath,
		Message:     fmt.Sprintf("Connected %s to SleekLocal Press2App MCP (%d tools, stdio).", spec.name, len(AllTools())),
	}, nil
}

// stripBOMAndJSONC removes a leading UTF-8 BOM, // line comments, /* */ block comments,
// and trailing commas outside quoted JSON strings so VS Code / Cursor / Windsurf JSONC files parse cleanly.
func stripBOMAndJSONC(raw []byte) []byte {
	src := bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	// Pass 1: strip comments outside double-quoted strings.
	noComments := make([]byte, 0, len(src))
	inString := false
	escaped := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inString {
			noComments = append(noComments, c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			noComments = append(noComments, c)
			continue
		}
		if c == '/' && i+1 < len(src) {
			next := src[i+1]
			if next == '/' {
				i += 2
				for i < len(src) && src[i] != '\n' {
					i++
				}
				if i < len(src) && src[i] == '\n' {
					noComments = append(noComments, '\n')
				}
				continue
			}
			if next == '*' {
				i += 2
				for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
					i++
				}
				if i+1 < len(src) {
					i++ // advance onto '/' so loop increment moves past "*/"
				}
				continue
			}
		}
		noComments = append(noComments, c)
	}

	// Pass 2: strip trailing commas immediately before '}' or ']' outside strings.
	out := make([]byte, 0, len(noComments))
	inString = false
	escaped = false
	for i := 0; i < len(noComments); i++ {
		c := noComments[i]
		if inString {
			out = append(out, c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			out = append(out, c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(noComments) && (noComments[j] == ' ' || noComments[j] == '\t' || noComments[j] == '\r' || noComments[j] == '\n') {
				j++
			}
			if j < len(noComments) && (noComments[j] == '}' || noComments[j] == ']') {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

func isEditorConnected(spec editorSpec, cfgPath string) (bool, string) {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return false, ""
	}
	if spec.format == "toml" {
		raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
		var doc map[string]any
		if _, err := toml.Decode(string(raw), &doc); err != nil {
			return false, ""
		}
		servers, ok := doc["mcp_servers"].(map[string]any)
		if !ok {
			return false, ""
		}
		entry, ok := servers["sleeklocal-press2app"].(map[string]any)
		if !ok {
			return false, ""
		}
		cmd, _ := entry["command"].(string)
		return cmd != "", cmd
	}

	cleaned := stripBOMAndJSONC(raw)
	var doc map[string]any
	if err := json.Unmarshal(cleaned, &doc); err != nil || doc == nil {
		return false, ""
	}
	servers, ok := doc[spec.rootKey].(map[string]any)
	if !ok {
		return false, ""
	}
	entry, ok := servers["sleeklocal-press2app"].(map[string]any)
	if !ok {
		return false, ""
	}
	cmd, _ := entry["command"].(string)
	return cmd != "", cmd
}

func writeEditorJSON(cfgPath, rootKey string, useVSCode bool, commandPath string) error {
	doc := map[string]any{}
	if raw, err := os.ReadFile(cfgPath); err == nil {
		cleaned := stripBOMAndJSONC(raw)
		if len(bytes.TrimSpace(cleaned)) > 0 {
			if uErr := json.Unmarshal(cleaned, &doc); uErr != nil {
				return fmt.Errorf("existing JSON in %s is invalid (backup preserved): %w", cfgPath, uErr)
			}
			if doc == nil {
				doc = map[string]any{}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	servers, ok := doc[rootKey].(map[string]any)
	if !ok || servers == nil {
		servers = map[string]any{}
	}
	entry := map[string]any{
		"command": commandPath,
		"args":    []string{"mcp"},
	}
	if useVSCode {
		entry["type"] = "stdio"
	}
	servers["sleeklocal-press2app"] = entry
	doc[rootKey] = servers

	encoded, err := json.MarshalIndent(doc, "", " ")
	if err != nil {
		return err
	}
	return writeFileAtomic(cfgPath, append(encoded, '\n'))
}

func writeCodexTOML(cfgPath, commandPath string) error {
	doc := map[string]any{}
	if raw, err := os.ReadFile(cfgPath); err == nil {
		raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
		if len(bytes.TrimSpace(raw)) > 0 {
			if _, dErr := toml.Decode(string(raw), &doc); dErr != nil {
				return fmt.Errorf("existing TOML in %s is invalid (backup preserved): %w", cfgPath, dErr)
			}
			if doc == nil {
				doc = map[string]any{}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	servers, ok := doc["mcp_servers"].(map[string]any)
	if !ok || servers == nil {
		servers = map[string]any{}
	}
	servers["sleeklocal-press2app"] = map[string]any{
		"command": commandPath,
		"args":    []string{"mcp"},
	}
	doc["mcp_servers"] = servers

	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(doc); err != nil {
		return err
	}
	return writeFileAtomic(cfgPath, buf.Bytes())
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
