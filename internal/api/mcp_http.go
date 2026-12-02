package api

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"astrolabe/internal/config"
	"astrolabe/internal/mcp"
)

// MCPConfigProvider dynamically reads live MCP enabled/auth state.
type MCPConfigProvider func() config.MCPConfig

func registerMCPRoutes(r *gin.Engine, srv *mcp.Server, cfgFn MCPConfigProvider) {
	if srv == nil {
		return
	}
	getCfg := func() config.MCPConfig {
		if cfgFn != nil {
			return cfgFn()
		}
		return config.MCPConfig{Enabled: true}
	}

	setCORS := func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization, X-API-Key, Mcp-Session-Id, MCP-Protocol-Version")
		c.Header("Access-Control-Expose-Headers", "Mcp-Session-Id, MCP-Protocol-Version")
	}

	guard := func(c *gin.Context) bool {
		setCORS(c)
		cfg := getCfg()
		if !cfg.Enabled {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "MCP server is disabled in Astrolabe System Settings",
			})
			return false
		}
		key := strings.TrimSpace(cfg.APIKey)
		if key == "" {
			return true
		}
		provided := extractMCPToken(c)
		if subtle.ConstantTimeCompare([]byte(provided), []byte(key)) != 1 {
			c.Header("WWW-Authenticate", `Bearer realm="astrolabe-mcp"`)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized: valid Bearer token or X-API-Key required",
			})
			return false
		}
		return true
	}

	// ---- Streamable HTTP transport (MCP 2025-03-26 / 2025-11-25) ----
	r.OPTIONS("/mcp", func(c *gin.Context) {
		setCORS(c)
		c.Status(http.StatusNoContent)
	})

	r.GET("/mcp", func(c *gin.Context) {
		if !guard(c) {
			return
		}
		// If client requests an SSE stream per Streamable HTTP spec, keep it open with heartbeats.
		if strings.Contains(strings.ToLower(c.GetHeader("Accept")), "text/event-stream") {
			c.Header("Content-Type", "text/event-stream")
			c.Header("Cache-Control", "no-cache")
			c.Header("Connection", "keep-alive")
			c.Header("X-Accel-Buffering", "no")
			c.Status(http.StatusOK)
			flusher, ok := c.Writer.(http.Flusher)
			if ok {
				_, _ = c.Writer.Write([]byte(": astrolabe-mcp stream ready\n\n"))
				flusher.Flush()
			}
			ticker := time.NewTicker(25 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-c.Request.Context().Done():
					return
				case <-ticker.C:
					if ok {
						_, _ = c.Writer.Write([]byte(": ping\n\n"))
						flusher.Flush()
					}
				}
			}
		}

		// Friendly discovery document for humans / curl probes.
		c.JSON(http.StatusOK, gin.H{
			"name":               mcp.ServerName,
			"protocol":           mcp.DefaultProtocolVersion,
			"transports":         []string{"streamable-http (/mcp)", "legacy-sse (/mcp/sse)"},
			"tools":              srv.ToolDefinitions(),
			"resources":          srv.ResourceDefinitions(),
			"auth_required":      strings.TrimSpace(getCfg().APIKey) != "",
			"documentation_hint": "Send JSON-RPC 2.0 POST requests to /mcp or connect an MCP client to this URL.",
		})
	})

	r.POST("/mcp", func(c *gin.Context) {
		if !guard(c) {
			return
		}
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
			return
		}
		trimmed := strings.TrimSpace(string(body))
		if trimmed == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "empty JSON-RPC body"})
			return
		}

		// Batch array support.
		if strings.HasPrefix(trimmed, "[") {
			var batch []json.RawMessage
			if err := json.Unmarshal([]byte(trimmed), &batch); err != nil {
				c.Data(http.StatusBadRequest, "application/json; charset=utf-8",
					[]byte(`{"jsonrpc":"2.0","error":{"code":-32700,"message":"Invalid JSON batch"}}`))
				return
			}
			if len(batch) == 0 {
				c.Data(http.StatusBadRequest, "application/json; charset=utf-8",
					[]byte(`{"jsonrpc":"2.0","error":{"code":-32600,"message":"Empty JSON-RPC batch"}}`))
				return
			}
			var responses []json.RawMessage
			var sidOut string
			for _, item := range batch {
				resp, isNotif, sid := srv.HandleRequest(c.Request.Context(), item)
				if sid != "" {
					sidOut = sid
				}
				if !isNotif && len(resp) > 0 {
					responses = append(responses, json.RawMessage(resp))
				}
			}
			if sidOut != "" {
				c.Header("Mcp-Session-Id", sidOut)
			}
			if len(responses) == 0 {
				c.Status(http.StatusAccepted)
				return
			}
			out, _ := json.Marshal(responses)
			writeMCPPostResponse(c, out)
			return
		}

		resp, isNotif, sid := srv.HandleRequest(c.Request.Context(), []byte(trimmed))
		if sid != "" {
			c.Header("Mcp-Session-Id", sid)
		}
		if isNotif || len(resp) == 0 {
			c.Status(http.StatusAccepted)
			return
		}
		writeMCPPostResponse(c, resp)
	})

	r.DELETE("/mcp", func(c *gin.Context) {
		if !guard(c) {
			return
		}
		if sid := strings.TrimSpace(c.GetHeader("Mcp-Session-Id")); sid != "" {
			srv.CloseSSESession(sid)
		}
		c.Status(http.StatusOK)
	})

	// ---- Legacy HTTP+SSE transport (MCP 2024-11-05) ----
	r.OPTIONS("/mcp/sse", func(c *gin.Context) {
		setCORS(c)
		c.Status(http.StatusNoContent)
	})
	r.OPTIONS("/mcp/message", func(c *gin.Context) {
		setCORS(c)
		c.Status(http.StatusNoContent)
	})

	r.GET("/mcp/sse", func(c *gin.Context) {
		if !guard(c) {
			return
		}
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")
		c.Status(http.StatusOK)

		flusher, ok := c.Writer.(http.Flusher)
		sid, ch := srv.CreateSSESession()
		defer srv.CloseSSESession(sid)

		endpoint := fmt.Sprintf("/mcp/message?sessionId=%s", sid)
		_, _ = fmt.Fprintf(c.Writer, "event: endpoint\ndata: %s\n\n", endpoint)
		if ok {
			flusher.Flush()
		}

		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-c.Request.Context().Done():
				return
			case msg, open := <-ch:
				if !open {
					return
				}
				_, _ = fmt.Fprintf(c.Writer, "event: message\ndata: %s\n\n", msg)
				if ok {
					flusher.Flush()
				}
			case <-ticker.C:
				_, _ = c.Writer.Write([]byte(": ping\n\n"))
				if ok {
					flusher.Flush()
				}
			}
		}
	})

	r.POST("/mcp/message", func(c *gin.Context) {
		if !guard(c) {
			return
		}
		sid := strings.TrimSpace(c.Query("sessionId"))
		if sid == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "sessionId query parameter required"})
			return
		}
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
			return
		}
		resp, isNotif, _ := srv.HandleRequest(c.Request.Context(), body)
		if !isNotif && len(resp) > 0 {
			if !srv.PushToSSESession(sid, resp) {
				c.JSON(http.StatusNotFound, gin.H{"error": "unknown or closed MCP SSE session"})
				return
			}
		}
		c.Status(http.StatusAccepted)
	})
}

func writeMCPPostResponse(c *gin.Context, payload []byte) {
	accept := strings.ToLower(c.GetHeader("Accept"))
	// Strict Streamable HTTP clients requesting SSE exclusively get an SSE event envelope.
	if strings.Contains(accept, "text/event-stream") && !strings.Contains(accept, "application/json") && !strings.Contains(accept, "*/*") {
		c.Header("Content-Type", "text/event-stream; charset=utf-8")
		c.Header("Cache-Control", "no-cache")
		c.Status(http.StatusOK)
		_, _ = fmt.Fprintf(c.Writer, "event: message\ndata: %s\n\n", payload)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", payload)
}

func extractMCPToken(c *gin.Context) string {
	auth := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	if k := strings.TrimSpace(c.GetHeader("X-API-Key")); k != "" {
		return k
	}
	return strings.TrimSpace(c.Query("api_key"))
}
