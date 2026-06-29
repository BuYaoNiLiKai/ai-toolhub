package filesystem

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
)

// Tool 文件系统工具
type Tool struct {
	allowedPaths []string // 允许访问的路径白名单
}

// New 创建文件系统工具
func New(allowedPaths []string) *Tool {
	return &Tool{allowedPaths: allowedPaths}
}

// Definition 返回工具定义
func (t *Tool) Definition() protocol.Tool {
	return protocol.Tool{
		Name:        "file-operations",
		Description: "文件和目录操作工具，支持读取文件、列出目录、搜索文件、写入文件等操作。",
		InputSchema: protocol.InputSchema{
			Type: "object",
			Properties: map[string]protocol.PropertyDef{
				"action": {
					Type:        "string",
					Description: "操作类型：read（读取文件）、list（列出目录）、write（写入文件）、search（搜索文件）",
					Enum:        []any{"read", "list", "write", "search"},
				},
				"path": {
					Type:        "string",
					Description: "文件或目录路径",
				},
				"content": {
					Type:        "string",
					Description: "写入的内容（仅在action为write时需要）",
				},
				"pattern": {
					Type:        "string",
					Description: "搜索模式（仅在action为search时需要），支持glob模式",
				},
			},
			Required: []string{"action", "path"},
		},
	}
}

// Execute 执行文件操作
func (t *Tool) Execute(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
	action, _ := params.Arguments["action"].(string)
	path, _ := params.Arguments["path"].(string)

	if path == "" {
		return t.errorResult("错误：请提供有效的路径"), nil
	}

	// 路径安全检查
	if !t.isPathAllowed(path) {
		return t.errorResult(fmt.Sprintf("错误：路径 '%s' 不在允许访问的范围内", path)), nil
	}

	switch action {
	case "read":
		return t.handleRead(ctx, path)
	case "list":
		return t.handleList(ctx, path)
	case "write":
		content, _ := params.Arguments["content"].(string)
		return t.handleWrite(ctx, path, content)
	case "search":
		pattern, _ := params.Arguments["pattern"].(string)
		return t.handleSearch(ctx, path, pattern)
	default:
		return t.errorResult(fmt.Sprintf("错误：不支持的操作 '%s'，支持的操作：read, list, write, search", action)), nil
	}
}

func (t *Tool) handleRead(ctx context.Context, path string) (*protocol.CallToolResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return t.errorResult(fmt.Sprintf("读取文件错误：%v", err)), nil
	}

	// 限制输出大小
	content := string(data)
	if len(content) > 50000 {
		content = content[:50000] + "\n... (内容已截断)"
	}

	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(content)},
	}, nil
}

func (t *Tool) handleList(ctx context.Context, path string) (*protocol.CallToolResult, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return t.errorResult(fmt.Sprintf("列出目录错误：%v", err)), nil
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("目录 '%s' 的内容：\n\n", path))

	for _, entry := range entries {
		info, _ := entry.Info()
		fileType := "📄"
		if entry.IsDir() {
			fileType = "📁"
		}
		size := ""
		if !entry.IsDir() {
			size = fmt.Sprintf(" (%d bytes)", info.Size())
		}
		result.WriteString(fmt.Sprintf("  %s %s%s\n", fileType, entry.Name(), size))
	}

	result.WriteString(fmt.Sprintf("\n共 %d 个项目", len(entries)))

	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(result.String())},
	}, nil
}

func (t *Tool) handleWrite(ctx context.Context, path, content string) (*protocol.CallToolResult, error) {
	if content == "" {
		return t.errorResult("错误：写入内容不能为空"), nil
	}

	// 确保父目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return t.errorResult(fmt.Sprintf("创建目录错误：%v", err)), nil
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return t.errorResult(fmt.Sprintf("写入文件错误：%v", err)), nil
	}

	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(fmt.Sprintf("成功写入文件：%s (%d bytes)", path, len(content)))},
	}, nil
}

func (t *Tool) handleSearch(ctx context.Context, dir, pattern string) (*protocol.CallToolResult, error) {
	if pattern == "" {
		pattern = "*"
	}

	var matches []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 跳过无法访问的路径
		}
		// 跳过隐藏目录
		if info.IsDir() && strings.HasPrefix(info.Name(), ".") && path != dir {
			return filepath.SkipDir
		}
		matched, _ := filepath.Match(pattern, info.Name())
		if matched {
			matches = append(matches, path)
		}
		return nil
	})

	if err != nil {
		return t.errorResult(fmt.Sprintf("搜索错误：%v", err)), nil
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("搜索 '%s' 在 '%s' 的结果：\n\n", pattern, dir))

	limit := 100
	for i, match := range matches {
		if i >= limit {
			result.WriteString(fmt.Sprintf("\n... 还有 %d 个结果未显示", len(matches)-limit))
			break
		}
		result.WriteString(fmt.Sprintf("  %s\n", match))
	}

	if len(matches) == 0 {
		result.WriteString("  未找到匹配的文件")
	} else {
		result.WriteString(fmt.Sprintf("\n共找到 %d 个匹配项", len(matches)))
	}

	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(result.String())},
	}, nil
}

// isPathAllowed 检查路径是否在白名单内
func (t *Tool) isPathAllowed(path string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}

	for _, allowed := range t.allowedPaths {
		absAllowed, err := filepath.Abs(allowed)
		if err != nil {
			continue
		}
		if strings.HasPrefix(absPath, absAllowed) {
			return true
		}
	}
	return false
}

func (t *Tool) errorResult(msg string) *protocol.CallToolResult {
	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(msg)},
		IsError: true,
	}
}
