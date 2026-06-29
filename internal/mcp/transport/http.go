package transport

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
)

// HTTPServerTransport HTTP服务端传输层
// 支持 Streamable HTTP (MCP 2026标准) 和 SSE 两种模式
type HTTPServerTransport struct {
	mu          sync.RWMutex
	mode        string // "streamable-http" 或 "sse"
	sessions    map[string]*HTTPSession
	sessionTTL  time.Duration
	msgHandler  func(*protocol.Message) *protocol.Message // 消息处理器
}

// HTTPSession HTTP会话
type HTTPSession struct {
	ID        string
	createdAt time.Time
	lastUsed  time.Time
	msgChan   chan *protocol.Message
	done      chan struct{}
}

// NewHTTPServerTransport 创建HTTP服务端传输
func NewHTTPServerTransport(mode string) *HTTPServerTransport {
	t := &HTTPServerTransport{
		mode:       mode,
		sessions:   make(map[string]*HTTPSession),
		sessionTTL: 30 * time.Minute,
	}

	// 定期清理过期会话
	go t.cleanupSessions()

	return t
}

// SetMessageHandler 设置消息处理器
func (t *HTTPServerTransport) SetMessageHandler(handler func(*protocol.Message) *protocol.Message) {
	t.msgHandler = handler
}

// ServeHTTP 处理HTTP请求
func (t *HTTPServerTransport) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch t.mode {
	case "streamable-http":
		t.handleStreamableHTTP(w, r)
	case "sse":
		t.handleSSE(w, r)
	default:
		http.Error(w, "unsupported transport mode", http.StatusInternalServerError)
	}
}

// handleStreamableHTTP 处理 Streamable HTTP 请求
func (t *HTTPServerTransport) handleStreamableHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 获取或创建会话
	sessionID := r.Header.Get("Mcp-Session-Id")
	if sessionID == "" {
		sessionID = t.createSession()
		w.Header().Set("Mcp-Session-Id", sessionID)
	}

	session := t.getSession(sessionID)
	if session == nil {
		session = t.createSessionWithID(sessionID)
	}

	// 读取请求body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	msg, err := protocol.UnmarshalMessage(body)
	if err != nil {
		http.Error(w, "invalid JSON-RPC message", http.StatusBadRequest)
		return
	}

	// 处理消息
	if t.msgHandler != nil {
		resp := t.msgHandler(msg)
		if resp != nil {
			w.Header().Set("Content-Type", "application/json")
			respData, err := resp.Marshal()
			if err != nil {
				http.Error(w, "failed to marshal response", http.StatusInternalServerError)
				return
			}
			w.Write(respData)
			return
		}
	}

	// 通知类消息不返回响应
	w.WriteHeader(http.StatusAccepted)
}

// handleSSE 处理 SSE 请求
func (t *HTTPServerTransport) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	// 获取或创建会话
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		sessionID = t.createSession()
	}

	session := t.getSession(sessionID)
	if session == nil {
		session = t.createSessionWithID(sessionID)
	}

	// SSE endpoint 端点信息（自动检测协议）
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	endpoint := fmt.Sprintf("%s://%s/mcp/message?session_id=%s",
		scheme, r.Host, sessionID)
	fmt.Fprintf(w, "data: %s\n\n", fmt.Sprintf(`{"endpoint":"%s"}`, endpoint))
	flusher.Flush()

	// 发送消息
	for {
		select {
		case msg := <-session.msgChan:
			data, _ := json.Marshal(msg)
			fmt.Fprintf(w, "data: %s\n\n", string(data))
			flusher.Flush()

		case <-r.Context().Done():
			t.removeSession(sessionID)
			return

		case <-session.done:
			return
		}
	}
}

// SendToSession 向指定会话发送消息
func (t *HTTPServerTransport) SendToSession(sessionID string, msg *protocol.Message) error {
	t.mu.RLock()
	session, exists := t.sessions[sessionID]
	t.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	session.lastUsed = time.Now()
	select {
	case session.msgChan <- msg:
		return nil
	case <-session.done:
		return fmt.Errorf("session closed")
	case <-time.After(5 * time.Second):
		return fmt.Errorf("send timeout")
	}
}

// createSession 创建新会话
func (t *HTTPServerTransport) createSession() string {
	id := fmt.Sprintf("mcp-%d", time.Now().UnixNano())
	t.createSessionWithID(id)
	return id
}

// createSessionWithID 使用指定ID创建会话
func (t *HTTPServerTransport) createSessionWithID(id string) *HTTPSession {
	t.mu.Lock()
	defer t.mu.Unlock()

	session := &HTTPSession{
		ID:        id,
		createdAt: time.Now(),
		lastUsed:  time.Now(),
		msgChan:   make(chan *protocol.Message, 100),
		done:      make(chan struct{}),
	}
	t.sessions[id] = session
	return session
}

// getSession 获取会话
func (t *HTTPServerTransport) getSession(id string) *HTTPSession {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.sessions[id]
}

// removeSession 移除会话
func (t *HTTPServerTransport) removeSession(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if session, exists := t.sessions[id]; exists {
		close(session.done)
		delete(t.sessions, id)
	}
}

// cleanupSessions 定期清理过期会话
func (t *HTTPServerTransport) cleanupSessions() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		t.mu.Lock()
		now := time.Now()
		for id, session := range t.sessions {
			if now.Sub(session.lastUsed) > t.sessionTTL {
				close(session.done)
				delete(t.sessions, id)
			}
		}
		t.mu.Unlock()
	}
}

// Ensure bufio is used (for stdio transport compatibility)
var _ = bufio.NewReader
