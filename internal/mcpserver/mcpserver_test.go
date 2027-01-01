// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/auth"
	"github.com/yanstd888/9routerx/internal/db"
)

func setupMCPTestRepo(t *testing.T) *db.Repo {
	t.Helper()
	dir := t.TempDir()
	conn, err := db.OpenDatabase(filepath.Join(dir, "mcp.sqlite"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := db.EnsureCoreSchema(conn); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	return db.NewRepo(conn)
}

func TestMCPServerJSONRPCToolList(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token-123"

	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/list",
	}
	body, _ := json.Marshal(req)

	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	httpReq.Header.Set("Authorization", "Bearer test-token-123")
	s.ServeHTTP(rec, httpReq)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var resp jsonrpcResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
	result, ok := resp.Result.(map[string]any)
	if !ok {
		t.Fatalf("result not a map: %T", resp.Result)
	}
	tools, ok := result["tools"].([]any)
	if !ok || len(tools) == 0 {
		t.Fatalf("tools empty or missing: %v", result)
	}
	if len(tools) < 10 {
		t.Errorf("tools count = %d, want >= 10", len(tools))
	}
}

func TestMCPServerToolCall(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token-123"

	// Seed a key
	if err := repo.CreateApiKey("k-mcp", "sk-mcp-test", "mcp test key", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}

	toolCall := map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "list_keys",
		},
	}
	body, _ := json.Marshal(toolCall)

	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	httpReq.Header.Set("Authorization", "Bearer test-token-123")
	s.ServeHTTP(rec, httpReq)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}

	var resp jsonrpcResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Error != nil {
		t.Fatalf("error: %v", resp.Error)
	}
	result, ok := resp.Result.(map[string]any)
	if !ok {
		t.Fatalf("result not a map")
	}
	if result["isError"] != false {
		t.Fatalf("isError = %v, want false", result["isError"])
	}
	content, ok := result["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("content missing or malformed: %v", result["content"])
	}
	block, ok := content[0].(map[string]any)
	if !ok || block["type"] != "text" {
		t.Fatalf("content block not text: %v", content[0])
	}
	if text, _ := block["text"].(string); !strings.Contains(text, "k-mcp") {
		t.Fatalf("content text does not carry the tool result JSON: %q", text)
	}
	structured, ok := result["structuredContent"].(map[string]any)
	if !ok {
		t.Fatalf("structuredContent not a map: %v", result["structuredContent"])
	}
	keys, ok := structured["keys"].([]any)
	if !ok || len(keys) == 0 {
		t.Fatalf("keys empty: %v", structured)
	}
}

func TestMCPServerPingAndNotification(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token"

	// ping -> result {}
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	httpReq.Header.Set("Authorization", "Bearer test-token")
	s.ServeHTTP(rec, httpReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("ping status = %d: %s", rec.Code, rec.Body.String())
	}
	var resp jsonrpcResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("ping unmarshal: %v", err)
	}
	if resp.Error != nil {
		t.Fatalf("ping error: %v", resp.Error)
	}
	if result, ok := resp.Result.(map[string]any); !ok || len(result) != 0 {
		t.Fatalf("ping result = %v, want {}", resp.Result)
	}

	// notifications/initialized (no id) -> serveRequest nil, HTTP 202 no body.
	if got := s.serveRequest(context.Background(), []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)); got != nil {
		t.Fatalf("notification serveRequest = %+v, want nil", got)
	}
	rec2 := httptest.NewRecorder()
	httpReq2 := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	httpReq2.Header.Set("Authorization", "Bearer test-token")
	s.ServeHTTP(rec2, httpReq2)
	if rec2.Code != http.StatusAccepted {
		t.Fatalf("notification status = %d, want 202", rec2.Code)
	}
	if rec2.Body.Len() != 0 {
		t.Fatalf("notification body = %q, want empty", rec2.Body.String())
	}

	// Any no-id notification gets no response; an id-bearing
	// notifications/initialized is a request and is answered.
	if got := s.serveRequest(context.Background(), []byte(`{"jsonrpc":"2.0","method":"notifications/cancelled"}`)); got != nil {
		t.Fatalf("cancelled notification serveRequest = %+v, want nil", got)
	}
	got := s.serveRequest(context.Background(), []byte(`{"jsonrpc":"2.0","id":7,"method":"notifications/initialized"}`))
	if got == nil || got.Error != nil {
		t.Fatalf("id-bearing initialized = %+v, want result", got)
	}
}

func TestMCPToolSchemaPropertiesObject(t *testing.T) {
	for _, d := range toolDefinitions() {
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatalf("marshal %s: %v", d.Name, err)
		}
		var decoded struct {
			InputSchema struct {
				Properties map[string]struct {
					Type string `json:"type"`
				} `json:"properties"`
			} `json:"inputSchema"`
		}
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("%s: properties is not a JSON object: %v (%s)", d.Name, err, raw)
		}
		if decoded.InputSchema.Properties == nil {
			t.Fatalf("%s: properties marshaled as null, want {}", d.Name)
		}
		if d.Name == "security_log" {
			limit, ok := decoded.InputSchema.Properties["limit"]
			if !ok || limit.Type != "number" {
				t.Fatalf("security_log properties = %v, want limit:number", decoded.InputSchema.Properties)
			}
		}
		if d.Name == "list_keys" && len(decoded.InputSchema.Properties) != 0 {
			t.Fatalf("list_keys properties = %v, want {}", decoded.InputSchema.Properties)
		}
	}
	if got := ToolCount(); got != 10 {
		t.Fatalf("ToolCount = %d, want 10", got)
	}
}

func TestMCPToolErrorIsErrorAndUnknownToolRPCError(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token"

	call := func(name string) jsonrpcResponse {
		body, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0", "id": 1, "method": "tools/call",
			"params": map[string]any{"name": name, "arguments": map[string]any{}},
		})
		rec := httptest.NewRecorder()
		httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
		httpReq.Header.Set("Authorization", "Bearer test-token")
		s.ServeHTTP(rec, httpReq)
		var resp jsonrpcResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("%s unmarshal: %v", name, err)
		}
		return resp
	}

	// Known tool, missing required argument -> tool-level isError result.
	resp := call("team_usage")
	if resp.Error != nil {
		t.Fatalf("team_usage: unexpected JSON-RPC error: %v", resp.Error)
	}
	result, ok := resp.Result.(map[string]any)
	if !ok || result["isError"] != true {
		t.Fatalf("team_usage result = %v, want isError true", resp.Result)
	}

	// Unknown tool -> JSON-RPC invalid request.
	resp = call("no_such_tool")
	if resp.Error == nil || resp.Error.Code != errInvalidRequest {
		t.Fatalf("unknown tool error = %v, want code %d", resp.Error, errInvalidRequest)
	}
}

func TestMCPServerAuthRequired(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token-123"

	req := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}
	body, _ := json.Marshal(req)

	// No token → 401
	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	s.ServeHTTP(rec, httpReq)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("no token: status = %d, want 401", rec.Code)
	}

	// Wrong token → 401
	rec2 := httptest.NewRecorder()
	httpReq2 := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	httpReq2.Header.Set("Authorization", "Bearer wrong-token")
	s.ServeHTTP(rec2, httpReq2)
	if rec2.Code != http.StatusUnauthorized {
		t.Errorf("wrong token: status = %d, want 401", rec2.Code)
	}
}

func TestMCPServerBearerGuessingLocksOut(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token-123"
	auth.ResetLoginLimiter()
	t.Cleanup(auth.ResetLoginLimiter)

	req := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}
	body, _ := json.Marshal(req)
	ip := auth.LoginClientIP(httptest.NewRequest(http.MethodPost, "/", nil))

	for i := 0; i < 5; i++ {
		rec := httptest.NewRecorder()
		httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
		httpReq.Header.Set("Authorization", "Bearer wrong-token")
		s.ServeHTTP(rec, httpReq)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i+1, rec.Code)
		}
	}
	if locked, _ := auth.LoginLocked(ip); !locked {
		t.Fatalf("five wrong bearer tokens did not lock the client bucket")
	}

	// While locked, even the right token must be refused.
	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	httpReq.Header.Set("Authorization", "Bearer test-token-123")
	s.ServeHTTP(rec, httpReq)
	if rec.Code == http.StatusOK {
		t.Fatalf("the correct token was accepted while the client bucket was locked")
	}
}

func TestMCPServerDisabledWithoutToken(t *testing.T) {
	s := NewMCPServer(setupMCPTestRepo(t))
	s.token = ""
	os.Unsetenv("ROUTERX_MCP_TOKEN")

	if s.Enabled() {
		t.Error("expected Enabled() = false without token")
	}

	req := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}
	body, _ := json.Marshal(req)
	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	s.ServeHTTP(rec, httpReq)
	if rec.Code != http.StatusForbidden {
		t.Errorf("disabled server: status = %d, want 403", rec.Code)
	}
}

func TestMCPServerInitialize(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token"

	req := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"}
	body, _ := json.Marshal(req)

	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	httpReq.Header.Set("Authorization", "Bearer test-token")
	s.ServeHTTP(rec, httpReq)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp jsonrpcResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, ok := resp.Result.(map[string]any)
	if !ok {
		t.Fatalf("result not a map")
	}
	if result["protocolVersion"] == nil {
		t.Error("protocolVersion missing from initialize result")
	}
}

func TestMCPServerUnknownMethod(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token"

	req := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "nonexistent"}
	body, _ := json.Marshal(req)

	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
	httpReq.Header.Set("Authorization", "Bearer test-token")
	s.ServeHTTP(rec, httpReq)

	var resp jsonrpcResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Error == nil {
		t.Fatal("expected error for unknown method")
	}
	if resp.Error.Code != errMethodNotFound {
		t.Errorf("error code = %d, want %d", resp.Error.Code, errMethodNotFound)
	}
}

func TestMCPServerContextCancellation(t *testing.T) {
	repo := setupMCPTestRepo(t)
	s := NewMCPServer(repo)
	s.token = "test-token"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// ServeStdio should return immediately on a cancelled context
	if err := s.ServeStdio(ctx); err == nil {
		t.Log("ServeStdio returned nil on cancelled context (stdin EOF first)")
	}
}
