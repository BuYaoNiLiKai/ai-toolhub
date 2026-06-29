package registry

import (
	"context"
	"testing"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
)

func TestRegistryRegisterAndList(t *testing.T) {
	reg := New()

	def := &ToolDef{
		Tool: protocol.Tool{
			Name:        "test-tool",
			Description: "A test tool",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.PropertyDef{
					"input": {Type: "string", Description: "test input"},
				},
				Required: []string{"input"},
			},
		},
		Handler: func(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
			return &protocol.CallToolResult{
				Content: []protocol.ContentItem{protocol.NewTextContent("test result")},
			}, nil
		},
	}

	if err := reg.Register(def); err != nil {
		t.Fatalf("register failed: %v", err)
	}

	if reg.Count() != 1 {
		t.Errorf("expected 1 tool, got %d", reg.Count())
	}

	tools := reg.List()
	if len(tools) != 1 {
		t.Errorf("expected 1 tool in list, got %d", len(tools))
	}
	if tools[0].Name != "test-tool" {
		t.Errorf("expected tool name test-tool, got %s", tools[0].Name)
	}
}

func TestRegistryDuplicateRegister(t *testing.T) {
	reg := New()

	def := &ToolDef{
		Tool: protocol.Tool{
			Name:        "test-tool",
			Description: "A test tool",
			InputSchema: protocol.InputSchema{Type: "object"},
		},
		Handler: func(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
			return &protocol.CallToolResult{
				Content: []protocol.ContentItem{protocol.NewTextContent("ok")},
			}, nil
		},
	}

	if err := reg.Register(def); err != nil {
		t.Fatalf("first register failed: %v", err)
	}

	if err := reg.Register(def); err == nil {
		t.Error("expected error on duplicate register")
	}
}

func TestRegistryExecute(t *testing.T) {
	reg := New()

	def := &ToolDef{
		Tool: protocol.Tool{
			Name:        "echo",
			Description: "Echo tool",
			InputSchema: protocol.InputSchema{Type: "object"},
		},
		Handler: func(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
			msg, _ := params.Arguments["message"].(string)
			return &protocol.CallToolResult{
				Content: []protocol.ContentItem{protocol.NewTextContent("echo: " + msg)},
			}, nil
		},
	}

	reg.Register(def)

	result, err := reg.Execute(context.Background(), &protocol.CallToolParams{
		Name:      "echo",
		Arguments: map[string]any{"message": "hello"},
	})
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if len(result.Content) != 1 {
		t.Fatalf("expected 1 content item, got %d", len(result.Content))
	}
	if result.Content[0].Text != "echo: hello" {
		t.Errorf("expected 'echo: hello', got '%s'", result.Content[0].Text)
	}
}

func TestRegistryUnregister(t *testing.T) {
	reg := New()

	def := &ToolDef{
		Tool: protocol.Tool{
			Name:        "temp-tool",
			Description: "Temporary",
			InputSchema: protocol.InputSchema{Type: "object"},
		},
		Handler: func(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
			return &protocol.CallToolResult{
				Content: []protocol.ContentItem{protocol.NewTextContent("ok")},
			}, nil
		},
	}

	reg.Register(def)
	if reg.Count() != 1 {
		t.Errorf("expected 1 tool, got %d", reg.Count())
	}

	if err := reg.Unregister("temp-tool"); err != nil {
		t.Fatalf("unregister failed: %v", err)
	}

	if reg.Count() != 0 {
		t.Errorf("expected 0 tools after unregister, got %d", reg.Count())
	}
}
