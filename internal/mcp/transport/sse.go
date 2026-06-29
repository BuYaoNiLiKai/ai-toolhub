package transport

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
)

// SSETransport SSE (Server-Sent Events) 传输
type SSETransport struct {
	mu      sync.Mutex
	w       http.ResponseWriter
	flusher http.Flusher
	done    chan struct{}
	msgChan chan *protocol.Message
}

// NewSSETransport 创建 SSE 传输
func NewSSETransport(w http.ResponseWriter) (*SSETransport, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("response writer does not support flushing")
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	return &SSETransport{
		w:       w,
		flusher: flusher,
		done:    make(chan struct{}),
		msgChan: make(chan *protocol.Message, 100),
	}, nil
}

// Read 从消息通道读取（由HTTP handler写入）
func (t *SSETransport) Read() (*protocol.Message, error) {
	select {
	case msg := <-t.msgChan:
		return msg, nil
	case <-t.done:
		return nil, fmt.Errorf("transport closed")
	}
}

// Write 以SSE格式写入响应
func (t *SSETransport) Write(msg *protocol.Message) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	_, err = fmt.Fprintf(t.w, "data: %s\n\n", string(data))
	if err != nil {
		return fmt.Errorf("write sse data: %w", err)
	}
	t.flusher.Flush()
	return nil
}

// SendMessage 从外部向消息通道发送消息（供HTTP handler使用）
func (t *SSETransport) SendMessage(msg *protocol.Message) {
	select {
	case t.msgChan <- msg:
	case <-t.done:
	}
}

// Close 关闭传输
func (t *SSETransport) Close() error {
	close(t.done)
	return nil
}

// StreamableHTTPTransport Streamable HTTP 传输（2026新标准）
type StreamableHTTPTransport struct {
	mu      sync.Mutex
	w       http.ResponseWriter
	flusher http.Flusher
	done    chan struct{}
	msgChan chan *protocol.Message
}

// NewStreamableHTTPTransport 创建 Streamable HTTP 传输
func NewStreamableHTTPTransport(w http.ResponseWriter) (*StreamableHTTPTransport, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("response writer does not support flushing")
	}

	return &StreamableHTTPTransport{
		w:       w,
		flusher: flusher,
		done:    make(chan struct{}),
		msgChan: make(chan *protocol.Message, 100),
	}, nil
}

// Read 从消息通道读取
func (t *StreamableHTTPTransport) Read() (*protocol.Message, error) {
	select {
	case msg := <-t.msgChan:
		return msg, nil
	case <-t.done:
		return nil, fmt.Errorf("transport closed")
	}
}

// Write 以 JSON 流格式写入（分块传输）
func (t *StreamableHTTPTransport) Write(msg *protocol.Message) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	// 每行一个JSON对象，以换行分隔
	_, err = fmt.Fprintf(t.w, "%s\n", string(data))
	if err != nil {
		return fmt.Errorf("write stream data: %w", err)
	}
	t.flusher.Flush()
	return nil
}

// SendMessage 从外部向消息通道发送消息
func (t *StreamableHTTPTransport) SendMessage(msg *protocol.Message) {
	select {
	case t.msgChan <- msg:
	case <-t.done:
	}
}

// Close 关闭传输
func (t *StreamableHTTPTransport) Close() error {
	close(t.done)
	return nil
}
