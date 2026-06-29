package transport

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
)

// Transport 传输层接口
type Transport interface {
	// Read 读取一条消息
	Read() (*protocol.Message, error)
	// Write 写入一条消息
	Write(msg *protocol.Message) error
	// Close 关闭传输
	Close() error
}

// StdioTransport 标准输入输出传输
type StdioTransport struct {
	reader  *bufio.Reader
	writer  io.Writer
	encoder *json.Encoder
	decoder *json.Decoder
}

// NewStdioTransport 创建 stdio 传输
func NewStdioTransport() *StdioTransport {
	reader := bufio.NewReader(os.Stdin)
	return &StdioTransport{
		reader:  reader,
		writer:  os.Stdout,
		encoder: json.NewEncoder(os.Stdout),
		decoder: json.NewDecoder(reader),
	}
}

// Read 从 stdin 读取一条 JSON-RPC 消息
// MCP stdio 格式：Content-Length: <bytes>\r\n\r\n<json>
func (t *StdioTransport) Read() (*protocol.Message, error) {
	// 读取 Content-Length 头
	var contentLength int
	for {
		line, err := t.reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("read header: %w", err)
		}

		// 空行表示头部结束
		if line == "\r\n" || line == "\n" {
			break
		}

		if _, err := fmt.Sscanf(line, "Content-Length: %d", &contentLength); err == nil {
			// 成功解析 Content-Length
		}
	}

	if contentLength <= 0 {
		return nil, fmt.Errorf("invalid content-length: %d", contentLength)
	}

	// 读取 JSON body
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(t.reader, body); err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	return protocol.UnmarshalMessage(body)
}

// Write 向 stdout 写入一条 JSON-RPC 消息
func (t *StdioTransport) Write(msg *protocol.Message) error {
	data, err := msg.Marshal()
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	// MCP stdio 格式
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(data))
	if _, err := t.writer.Write([]byte(header)); err != nil {
		return fmt.Errorf("write header: %w", err)
	}
	if _, err := t.writer.Write(data); err != nil {
		return fmt.Errorf("write body: %w", err)
	}

	return nil
}

// Close 关闭传输
func (t *StdioTransport) Close() error {
	return nil
}
