package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/lifecycle"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/registry"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/transport"

	"go.uber.org/zap"
)

// MCPServer MCP 服务端
type MCPServer struct {
	registry   *registry.Registry
	lifecycle  *lifecycle.Manager
	serverInfo protocol.ServerInfo
	transport  transport.Transport
	logger     *zap.Logger
}

// NewMCPServer 创建 MCP 服务端
func NewMCPServer(reg *registry.Registry, lm *lifecycle.Manager, info protocol.ServerInfo) *MCPServer {
	return &MCPServer{
		registry:   reg,
		lifecycle:  lm,
		serverInfo: info,
		logger:     zap.L(),
	}
}

// Serve 启动服务，处理来自传输层的消息
func (s *MCPServer) Serve(ctx context.Context, t transport.Transport) error {
	s.transport = t

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		msg, err := t.Read()
		if err != nil {
			if err == io.EOF {
				s.logger.Info("client disconnected")
				return nil
			}
			s.logger.Error("read message error", zap.Error(err))
			return err
		}

		s.handleMessage(ctx, msg)
	}
}

// handleMessage 处理消息
func (s *MCPServer) handleMessage(ctx context.Context, msg *protocol.Message) {
	s.logger.Debug("received message",
		zap.String("method", msg.Method),
		zap.Any("id", msg.ID),
	)

	// 通知消息不需要响应
	if msg.IsNotification() {
		s.handleNotification(ctx, msg)
		return
	}

	// 请求消息需要响应
	result, err := s.handleRequest(ctx, msg)
	if err != nil {
		errResp := protocol.NewErrorResponse(msg.ID, -32603, err.Error(), nil)
		s.transport.Write(errResp)
		return
	}

	if result != nil {
		resp, _ := protocol.NewResponse(msg.ID, result)
		s.transport.Write(resp)
	}
}

// handleRequest 处理请求
func (s *MCPServer) handleRequest(ctx context.Context, msg *protocol.Message) (any, error) {
	switch msg.Method {
	// 生命周期方法
	case protocol.MethodInitialize:
		var params protocol.InitializeParams
		if err := json.Unmarshal(msg.Params, &params); err != nil {
			return nil, fmt.Errorf("invalid initialize params: %w", err)
		}
		return s.lifecycle.Initialize(&params)

	case protocol.MethodPing:
		return s.lifecycle.HandlePing(ctx)

	case protocol.MethodShutdown:
		s.lifecycle.Shutdown()
		return nil, nil

	// 工具方法
	case protocol.MethodToolsList:
		return &protocol.ListToolsResult{
			Tools: s.registry.List(),
		}, nil

	case protocol.MethodToolsCall:
		var params protocol.CallToolParams
		if err := json.Unmarshal(msg.Params, &params); err != nil {
			return nil, fmt.Errorf("invalid call tool params: %w", err)
		}
		return s.registry.Execute(ctx, &params)

	default:
		return nil, fmt.Errorf("unknown method: %s", msg.Method)
	}
}

// handleNotification 处理通知
func (s *MCPServer) handleNotification(ctx context.Context, msg *protocol.Message) {
	switch msg.Method {
	case protocol.MethodInitialized:
		s.logger.Info("client initialized",
			zap.Any("clientInfo", s.lifecycle.ClientInfo()),
		)

	case protocol.MethodExit:
		s.logger.Info("client requested exit")
		s.lifecycle.Exit()

	default:
		s.logger.Debug("unhandled notification", zap.String("method", msg.Method))
	}
}

// Close 关闭服务
func (s *MCPServer) Close() {
	s.lifecycle.Shutdown()
	if s.transport != nil {
		s.transport.Close()
	}
}
