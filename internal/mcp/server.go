// Package mcp implements a built-in Model Context Protocol (MCP) server for
// Astrolabe Panel, allowing LLMs and coding agents to inspect dashboard layout,
// app catalog, IP/port inventory, and add/update/organize navigation apps live.
//
// Supported protocol versions: 2025-03-26 (Streamable HTTP) and 2024-11-05 (SSE).
package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"astrolabe/internal/core/iconify"
	"astrolabe/internal/events"
	"astrolabe/internal/probe"
	"astrolabe/internal/store"
)

const (
	ServerName             = "astrolabe-panel"
	DefaultProtocolVersion = "2025-03-26"
)

// Deps supplies live runtime services to the MCP server.
type Deps struct {
	Version   string
	Store     *store.Store
	Hub       *events.Hub
	Scheduler *probe.Scheduler
	Iconify   *iconify.Proxy
	Logger    *slog.Logger
}

// ToolDefinition follows the MCP tools/list schema.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// ResourceDefinition follows the MCP resources/list schema.
type ResourceDefinition struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MimeType    string `json:"mimeType"`
}

// PromptDefinition follows the MCP prompts/list schema.
type PromptDefinition struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

// PromptArgument describes a prompt template parameter.
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required,omitempty"`
}

// ToolHandler executes a named MCP tool call.
type ToolHandler func(ctx context.Context, args json.RawMessage) (any, error)

// Server processes MCP JSON-RPC 2.0 requests and manages SSE sessions.
type Server struct {
	deps      Deps
	tools     []ToolDefinition
	handlers  map[string]ToolHandler
	resources []ResourceDefinition
	prompts   []PromptDefinition

	mu       sync.RWMutex
	sessions map[string]*sseSession
}

type sseSession struct {
	id        string
	ch        chan []byte
	createdAt time.Time
}

// NewServer constructs a configured MCP server with all Astrolabe tools/resources.
func NewServer(deps Deps) *Server {
	if deps.Version == "" {
		deps.Version = "v2.0.0"
	}
	if deps.Logger == nil {
		deps.Logger = slog.Default().With("module", "mcp")
	}
	s := &Server{
		deps:     deps,
		handlers: make(map[string]ToolHandler),
		sessions: make(map[string]*sseSession),
	}
	s.registerTools()
	s.registerResources()
	s.registerPrompts()
	return s
}

// ToolDefinitions returns a copy of registered tool definitions (for admin UI / discovery).
func (s *Server) ToolDefinitions() []ToolDefinition {
	out := make([]ToolDefinition, len(s.tools))
	copy(out, s.tools)
	return out
}

// ResourceDefinitions returns a copy of registered MCP resources.
func (s *Server) ResourceDefinitions() []ResourceDefinition {
	out := make([]ResourceDefinition, len(s.resources))
	copy(out, s.resources)
	return out
}

// CallToolDirect invokes an MCP tool directly (used by admin test console & tests).
func (s *Server) CallToolDirect(ctx context.Context, name string, args json.RawMessage) (any, error) {
	fn, ok := s.handlers[name]
	if !ok {
		return nil, fmt.Errorf("unknown tool %q", name)
	}
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}
	return fn(ctx, args)
}

// CreateSSESession registers a new legacy SSE session channel.
func (s *Server) CreateSSESession() (string, <-chan []byte) {
	id := newSessionID()
	sess := &sseSession{
		id:        id,
		ch:        make(chan []byte, 32),
		createdAt: time.Now().UTC(),
	}
	s.mu.Lock()
	s.sessions[id] = sess
	s.mu.Unlock()
	return id, sess.ch
}

// CloseSSESession removes and closes an SSE session safely under write lock
// so concurrent PushToSSESession callers can never send on a closed channel.
func (s *Server) CloseSSESession(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[id]; ok {
		delete(s.sessions, id)
		close(sess.ch)
	}
}

// PushToSSESession delivers a JSON-RPC payload to an active legacy SSE stream.
// Holds RLock across the non-blocking send to prevent closing races.
func (s *Server) PushToSSESession(id string, payload []byte) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[id]
	if !ok {
		return false
	}
	select {
	case sess.ch <- payload:
		return true
	default:
		return false
	}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// HandleRequest processes a single JSON-RPC 2.0 MCP message.
// Returns (responseJSON, isNotification, newSessionID).
func (s *Server) HandleRequest(ctx context.Context, body []byte) ([]byte, bool, string) {
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			Error:   &rpcError{Code: -32700, Message: "Parse error: " + err.Error()},
		}), false, ""
	}
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32600, Message: "Invalid JSON-RPC version"},
		}), false, ""
	}

	isNotification := len(req.ID) == 0 || string(req.ID) == "null"

	// Notifications do not expect a JSON-RPC response body.
	if isNotification && (req.Method == "notifications/initialized" ||
		req.Method == "notifications/cancelled" ||
		req.Method == "notifications/roots/list_changed") {
		return nil, true, ""
	}

	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		proto := negotiateProtocol(p.ProtocolVersion)
		sid := newSessionID()
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": proto,
				"capabilities": map[string]any{
					"tools":     map[string]any{"listChanged": false},
					"resources": map[string]any{"subscribe": false, "listChanged": false},
					"prompts":   map[string]any{"listChanged": false},
				},
				"serverInfo": map[string]any{
					"name":    ServerName,
					"version": s.deps.Version,
				},
				"instructions": "Astrolabe Panel MCP Server: inspect the user's NAS navigation dashboard layout, apps, IPs/ports, search Iconify icons, and add/update/organize apps with rich descriptions and categories.",
			},
		}), false, sid

	case "ping":
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		}), false, ""

	case "tools/list":
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": s.tools},
		}), false, ""

	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || p.Name == "" {
			return marshalResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "Invalid tools/call params: name required"},
			}), false, ""
		}
		fn, ok := s.handlers[p.Name]
		if !ok {
			return marshalResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32601, Message: fmt.Sprintf("Unknown tool: %s", p.Name)},
			}), false, ""
		}
		args := p.Arguments
		if len(args) == 0 {
			args = json.RawMessage("{}")
		}
		res, err := fn(ctx, args)
		if err != nil {
			return marshalResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"isError": true,
					"content": []map[string]any{
						{"type": "text", "text": err.Error()},
					},
				},
			}), false, ""
		}
		pretty, _ := json.MarshalIndent(res, "", "  ")
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"isError":           false,
				"structuredContent": res,
				"content": []map[string]any{
					{"type": "text", "text": string(pretty)},
				},
			},
		}), false, ""

	case "resources/list":
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"resources": s.resources},
		}), false, ""

	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || p.URI == "" {
			return marshalResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "Invalid resources/read params: uri required"},
			}), false, ""
		}
		data, err := s.readResource(ctx, p.URI)
		if err != nil {
			code := -32603
			if errors.Is(err, errResourceNotFound) {
				code = -32002
			}
			return marshalResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: code, Message: err.Error()},
			}), false, ""
		}
		pretty, _ := json.MarshalIndent(data, "", "  ")
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"contents": []map[string]any{
					{
						"uri":      p.URI,
						"mimeType": "application/json",
						"text":     string(pretty),
					},
				},
			},
		}), false, ""

	case "prompts/list":
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"prompts": s.prompts},
		}), false, ""

	case "prompts/get":
		var p struct {
			Name      string            `json:"name"`
			Arguments map[string]string `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || p.Name == "" {
			return marshalResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "Invalid prompts/get params: name required"},
			}), false, ""
		}
		promptRes, err := s.getPrompt(p.Name, p.Arguments)
		if err != nil {
			return marshalResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: err.Error()},
			}), false, ""
		}
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  promptRes,
		}), false, ""

	default:
		if isNotification {
			return nil, true, ""
		}
		return marshalResp(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: fmt.Sprintf("Method not found: %s", req.Method)},
		}), false, ""
	}
}

func negotiateProtocol(clientVer string) string {
	switch clientVer {
	case "2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25":
		return clientVer
	default:
		return DefaultProtocolVersion
	}
}

func marshalResp(r rpcResponse) []byte {
	b, _ := json.Marshal(r)
	return b
}

func newSessionID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
