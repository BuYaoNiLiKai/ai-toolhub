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
	Registry   *registry.Registry
	lifecycle  *lifecycle.Manager
	serverInfo protocol.ServerInfo
	transport  transport.Transport
	logger     *zap.SugaredLogger
}

// NewMCPServer 创建 MCP 服务端
func NewMCPServer(reg *registry.Registry, lm *lifecycle.Manager, info protocol.ServerInfo) *MCPServer {
	return &MCPServer{
		Registry:   reg,
		lifecycle:  lm,
		serverInfo: info,
		logger:     zap.L().Sugar(),
	}
}

// Serve 启动服务，处理来自传输层的消息（stdio模式）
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
			s.logger.Errorw("read message error", "error", err)
			return err
		}

		// stdio模式下需要自己写回响应
		resp := s.HandleMessage(ctx, msg)
		if resp != nil && s.transport != nil {
			if err := s.transport.Write(resp); err != nil {
				s.logger.Errorw("failed to write response", "error", err)
			}
		}
	}
}

// HandleMessage 处理单条消息并返回响应（供HTTP模式使用）
func (s *MCPServer) HandleMessage(ctx context.Context, msg *protocol.Message) *protocol.Message {
	s.logger.Debugw("received message",
		"method", msg.Method,
		"id", msg.ID,
	)

	// 通知消息不需要响应
	if msg.IsNotification() {
		s.handleNotification(ctx, msg)
		return nil
	}

	// 请求消息需要响应
	result, err := s.handleRequest(ctx, msg)
	if err != nil {
		return protocol.NewErrorResponse(msg.ID, -32603, err.Error(), nil)
	}

	if result != nil {
		resp, respErr := protocol.NewResponse(msg.ID, result)
		if respErr != nil {
			return protocol.NewErrorResponse(msg.ID, -32603, respErr.Error(), nil)
		}
		return resp
	}

	return nil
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
			Tools: s.Registry.List(),
		}, nil

	case protocol.MethodToolsCall:
		var params protocol.CallToolParams
		if err := json.Unmarshal(msg.Params, &params); err != nil {
			return nil, fmt.Errorf("invalid call tool params: %w", err)
		}
		return s.Registry.Execute(ctx, &params)

	default:
		return nil, fmt.Errorf("unknown method: %s", msg.Method)
	}
}

// handleNotification 处理通知
func (s *MCPServer) handleNotification(ctx context.Context, msg *protocol.Message) {
	switch msg.Method {
	case protocol.MethodInitialized:
		s.logger.Infow("client initialized",
			"clientInfo", s.lifecycle.ClientInfo(),
		)

	case protocol.MethodExit:
		s.logger.Info("client requested exit")
		s.lifecycle.Exit()

	default:
		s.logger.Debugw("unhandled notification", "method", msg.Method)
	}
}

// Close 关闭服务
func (s *MCPServer) Close() {
	s.lifecycle.Shutdown()
	if s.transport != nil {
		s.transport.Close()
	}
}
