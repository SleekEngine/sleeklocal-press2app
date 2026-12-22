// Package mcp implements SleekLocal Press2App's ultra-lightweight thin stdio MCP server.
// CRITICAL INVARIANT: This package MUST NEVER import modernc.org/sqlite or internal/state.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// AgentInstructions provides concise guidance to connected AI coding editors.
const AgentInstructions = `You are connected to SleekLocal Press2App — an offline-first WordPress-to-Native-Mobile app studio (Expo SDK 58).
Rules:
1. Never embed or request WooCommerce Admin API secrets (ck_/cs_). Press2App uses public WordPress REST (/wp-json/wp/v2) and WooCommerce Store API (/wp-json/wc/store/v1).
2. Always respect AI Lock: if a tool returns PROTECTED_APP_BLOCKED or PROTECTED_SCREEN_BLOCKED, do not retry around it; ask the user to unlock the screen or app.
3. Call project_status and catalog_list (20 starter kits, 39 visual blocks, 15 presets) before proposing edits; run wp_diagnose, wp_discover_apis, and wp_legal_discover on live WordPress URLs so bindings and legal policies match real site data.
4. Use theme_update for brand colors, gradients, surface_mood (clean|tinted|warm_paper|midnight), navigation_mode (tabs|tabs_drawer|drawer_only), tab_bar_style (6 styles), and drawer options; use tabs_update for bottom tab actions and system_screens_update for splash/welcome/auth/legal pages.
5. Snapshots are created automatically before mutating edits; verify visual results with app_screenshot and run app_compliance_check (22 rules) before export_expo.`

// RPCCaller bridges MCP tool calls to slpress2appd over its verified Windows Named Pipe.
type RPCCaller interface {
	Call(ctx context.Context, op string, params any, out any) error
}

// PipeCaller calls slpress2appd via ipc.CallPipe.
type PipeCaller struct {
	Opts ipc.ClientOptions
}

func (p PipeCaller) Call(ctx context.Context, op string, params any, out any) error {
	_, err := ipc.CallPipe(ctx, p.Opts, op, params, out)
	return err
}

// ToolDef describes one MCP tool entry.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Server handles MCP JSON-RPC 2.0 requests and routes tool invocations to slpress2appd.
type Server struct {
	version string
	caller  RPCCaller
	tools   []ToolDef
}

// NewServer constructs a thin MCP Server backed by caller.
func NewServer(version string, caller RPCCaller) *Server {
	return &Server{
		version: version,
		caller:  caller,
		tools:   AllTools(),
	}
}

// ServeStdio runs MCP JSON-RPC 2.0 over newline-delimited stdin/stdout (zero open TCP ports).
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)

	var writeMu sync.Mutex
	writeJSON := func(v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		_, err = out.Write(append(b, '\n'))
		return err
	}

	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		resp := s.HandleRaw(ctx, []byte(line))
		if resp != nil {
			if err := writeJSON(resp); err != nil {
				return err
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// HandleRaw processes one JSON-RPC 2.0 frame and returns a response (nil for notifications).
func (s *Server) HandleRaw(ctx context.Context, raw []byte) *jsonRPCResponse {
	var req jsonRPCRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &jsonRPCError{Code: -32700, Message: "Parse error: " + err.Error()},
		}
	}
	isNotification := len(req.ID) == 0 || string(req.ID) == "null"

	switch req.Method {
	case "initialize":
		if isNotification {
			return nil
		}
		var initParams struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &initParams)
		proto := initParams.ProtocolVersion
		if proto == "" {
			proto = "2025-03-26"
		}
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": proto,
				"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
				"serverInfo":      map[string]any{"name": "sleeklocal-press2app", "version": s.version},
				"instructions":    AgentInstructions,
			},
		}
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "ping":
		if isNotification {
			return nil
		}
		return &jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		if isNotification {
			return nil
		}
		return &jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": s.tools}}
	case "tools/call":
		var cp struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &cp); err != nil || cp.Name == "" {
			if isNotification {
				return nil
			}
			return &jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &jsonRPCError{Code: -32602, Message: "Invalid tools/call params: missing tool name"},
			}
		}
		data, err := s.dispatchTool(ctx, cp.Name, cp.Arguments)
		if isNotification {
			return nil
		}
		if err != nil {
			apiErr := ipc.AsAPIError(err)
			errEnvelope := map[string]any{
				"schema":    ipc.SchemaVersion,
				"ok":        false,
				"code":      apiErr.Code,
				"message":   ipc.RedactString(apiErr.Message),
				"hint":      ipc.RedactString(apiErr.Hint),
				"retryable": apiErr.Retryable,
			}
			b, _ := json.Marshal(errEnvelope)
			return &jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"isError": true,
					"content": []map[string]any{{"type": "text", "text": string(b)}},
				},
			}
		}
		// Always redact any secrets from MCP output before returning to an AI model!
		safeData := ipc.RedactAny(data)
		b, _ := json.Marshal(map[string]any{
			"schema": ipc.SchemaVersion,
			"ok":     true,
			"data":   safeData,
		})
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"isError": false,
				"content": []map[string]any{{"type": "text", "text": string(b)}},
			},
		}
	default:
		if isNotification {
			return nil
		}
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &jsonRPCError{Code: -32601, Message: fmt.Sprintf("Method not found: %s", req.Method)},
		}
	}
}
