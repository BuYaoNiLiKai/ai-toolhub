package httpclient

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
)

// Tool HTTP客户端工具
type Tool struct {
	client  *http.Client
	timeout time.Duration
}

// New 创建HTTP客户端工具
func New(timeout time.Duration) *Tool {
	return &Tool{
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
		timeout: timeout,
	}
}

// Definition 返回工具定义
func (t *Tool) Definition() protocol.Tool {
	return protocol.Tool{
		Name:        "http-client",
		Description: "发送HTTP请求并获取响应。支持GET、POST、PUT、DELETE等方法，可自定义请求头和请求体。",
		InputSchema: protocol.InputSchema{
			Type: "object",
			Properties: map[string]protocol.PropertyDef{
				"url": {
					Type:        "string",
					Description: "请求URL",
				},
				"method": {
					Type:        "string",
					Description: "HTTP方法：GET、POST、PUT、DELETE等，默认GET",
					Default:     "GET",
				},
				"headers": {
					Type:        "object",
					Description: "请求头（JSON对象格式）",
				},
				"body": {
					Type:        "string",
					Description: "请求体内容",
				},
				"timeout": {
					Type:        "number",
					Description: "请求超时时间（秒），默认30秒",
					Default:     30.0,
				},
			},
			Required: []string{"url"},
		},
	}
}

// Execute 执行HTTP请求
func (t *Tool) Execute(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
	url, _ := params.Arguments["url"].(string)
	if url == "" {
		return t.errorResult("错误：请提供有效的URL"), nil
	}

	method, _ := params.Arguments["method"].(string)
	if method == "" {
		method = "GET"
	}
	method = strings.ToUpper(method)

	// 请求体
	var bodyReader io.Reader
	if body, ok := params.Arguments["body"].(string); ok && body != "" {
		bodyReader = strings.NewReader(body)
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return t.errorResult(fmt.Sprintf("创建请求错误：%v", err)), nil
	}

	// 设置请求头
	if headers, ok := params.Arguments["headers"].(map[string]any); ok {
		for k, v := range headers {
			req.Header.Set(k, fmt.Sprintf("%v", v))
		}
	}

	// 发送请求
	start := time.Now()
	resp, err := t.client.Do(req)
	if err != nil {
		return t.errorResult(fmt.Sprintf("请求错误：%v", err)), nil
	}
	defer resp.Body.Close()

	elapsed := time.Since(start)

	// 读取响应体
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 100*1024)) // 限制100KB
	if err != nil {
		return t.errorResult(fmt.Sprintf("读取响应错误：%v", err)), nil
	}

	// 构建结果
	var result strings.Builder
	result.WriteString(fmt.Sprintf("HTTP %s %s\n", method, url))
	result.WriteString(fmt.Sprintf("状态码：%d %s\n", resp.StatusCode, resp.Status))
	result.WriteString(fmt.Sprintf("耗时：%v\n", elapsed))
	result.WriteString(fmt.Sprintf("响应大小：%d bytes\n\n", len(respBody)))

	// 响应头
	result.WriteString("响应头：\n")
	for k, v := range resp.Header {
		result.WriteString(fmt.Sprintf("  %s: %s\n", k, strings.Join(v, ", ")))
	}

	// 响应体
	result.WriteString("\n响应体：\n")
	result.WriteString(string(respBody))

	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(result.String())},
	}, nil
}

func (t *Tool) errorResult(msg string) *protocol.CallToolResult {
	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(msg)},
		IsError: true,
	}
}
