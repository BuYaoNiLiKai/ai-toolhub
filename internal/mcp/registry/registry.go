package registry

import (
	"context"
	"fmt"
	"sync"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
)

// ToolHandler 工具执行函数类型
type ToolHandler func(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error)

// ToolDef 工具定义（包含元数据和处理器）
type ToolDef struct {
	Tool    protocol.Tool
	Handler ToolHandler
}

// Registry 工具注册中心
type Registry struct {
	mu    sync.RWMutex
	tools map[string]*ToolDef
}

// New 创建新的注册中心
func New() *Registry {
	return &Registry{
		tools: make(map[string]*ToolDef),
	}
}

// Register 注册工具
func (r *Registry) Register(def *ToolDef) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if def.Tool.Name == "" {
		return fmt.Errorf("tool name cannot be empty")
	}
	if def.Handler == nil {
		return fmt.Errorf("tool handler cannot be nil for %s", def.Tool.Name)
	}

	if _, exists := r.tools[def.Tool.Name]; exists {
		return fmt.Errorf("tool already registered: %s", def.Tool.Name)
	}

	r.tools[def.Tool.Name] = def
	return nil
}

// Unregister 注销工具
func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tools[name]; !exists {
		return fmt.Errorf("tool not found: %s", name)
	}

	delete(r.tools, name)
	return nil
}

// Get 获取单个工具
func (r *Registry) Get(name string) (*ToolDef, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	def, exists := r.tools[name]
	if !exists {
		return nil, fmt.Errorf("tool not found: %s", name)
	}
	return def, nil
}

// List 获取所有工具列表
func (r *Registry) List() []protocol.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]protocol.Tool, 0, len(r.tools))
	for _, def := range r.tools {
		tools = append(tools, def.Tool)
	}
	return tools
}

// Execute 执行工具
func (r *Registry) Execute(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
	def, err := r.Get(params.Name)
	if err != nil {
		return nil, err
	}

	return def.Handler(ctx, params)
}

// Count 获取已注册工具数量
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.tools)
}
