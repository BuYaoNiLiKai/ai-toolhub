package lifecycle

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/registry"
)

// State 服务生命周期状态
type State int32

const (
	StateUninitialized State = iota
	StateInitializing
	StateRunning
	StateShuttingDown
	StateExited
)

func (s State) String() string {
	switch s {
	case StateUninitialized:
		return "uninitialized"
	case StateInitializing:
		return "initializing"
	case StateRunning:
		return "running"
	case StateShuttingDown:
		return "shutting_down"
	case StateExited:
		return "exited"
	default:
		return "unknown"
	}
}

// Manager 生命周期管理器
type Manager struct {
	state    atomic.Int32
	mu       sync.RWMutex
	info     protocol.ServerInfo
	registry *registry.Registry
	// 客户端信息
	clientInfo *protocol.ClientInfo
	// 服务端能力
	capabilities protocol.ServerCapabilities
}

// NewManager 创建生命周期管理器
func NewManager(info protocol.ServerInfo, reg *registry.Registry) *Manager {
	m := &Manager{
		info:     info,
		registry: reg,
		capabilities: protocol.ServerCapabilities{
			Tools: &protocol.ToolsCapability{
				ListChanged: false,
			},
		},
	}
	m.state.Store(int32(StateUninitialized))
	return m
}

// Initialize 处理初始化请求
func (m *Manager) Initialize(params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if State(m.state.Load()) != StateUninitialized {
		return nil, fmt.Errorf("server already initialized")
	}

	m.state.Store(int32(StateInitializing))
	m.clientInfo = &params.ClientInfo

	result := &protocol.InitializeResult{
		ProtocolVersion: protocol.MCPVersion,
		Capabilities:    m.capabilities,
		ServerInfo:      m.info,
	}

	m.state.Store(int32(StateRunning))
	return result, nil
}

// HandlePing 处理 ping
func (m *Manager) HandlePing(ctx context.Context) (*protocol.PingResult, error) {
	if !m.IsRunning() {
		return nil, fmt.Errorf("server not running")
	}
	return &protocol.PingResult{}, nil
}

// Shutdown 处理关闭
func (m *Manager) Shutdown() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.state.Store(int32(StateShuttingDown))
	return nil
}

// Exit 退出
func (m *Manager) Exit() {
	m.state.Store(int32(StateExited))
}

// IsRunning 是否正在运行
func (m *Manager) IsRunning() bool {
	return State(m.state.Load()) == StateRunning
}

// State 获取当前状态
func (m *Manager) State() State {
	return State(m.state.Load())
}

// ClientInfo 获取客户端信息
func (m *Manager) ClientInfo() *protocol.ClientInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.clientInfo
}
