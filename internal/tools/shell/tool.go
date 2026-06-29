package shell

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
)

// Tool Shell命令执行工具
type Tool struct {
	timeout     time.Duration
	allowedCmds []string // 允许执行的命令白名单
}

// New 创建Shell工具
func New(timeout time.Duration, allowedCmds []string) *Tool {
	return &Tool{
		timeout:     timeout,
		allowedCmds: allowedCmds,
	}
}

// Definition 返回工具定义
func (t *Tool) Definition() protocol.Tool {
	return protocol.Tool{
		Name:        "shell-executor",
		Description: "在安全沙箱中执行Shell命令。仅允许执行白名单中的命令，且有超时限制。",
		InputSchema: protocol.InputSchema{
			Type: "object",
			Properties: map[string]protocol.PropertyDef{
				"command": {
					Type:        "string",
					Description: "要执行的Shell命令",
				},
				"args": {
					Type:        "array",
					Description: "命令参数列表",
				},
				"workdir": {
					Type:        "string",
					Description: "工作目录",
				},
			},
			Required: []string{"command"},
		},
	}
}

// Execute 执行Shell命令
func (t *Tool) Execute(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
	command, _ := params.Arguments["command"].(string)
	if command == "" {
		return t.errorResult("错误：请提供要执行的命令"), nil
	}

	// 安全检查：仅允许白名单中的命令
	if !t.isCommandAllowed(command) {
		return t.errorResult(fmt.Sprintf("错误：命令 '%s' 不在允许执行的白名单中。允许的命令：%s",
			command, strings.Join(t.allowedCmds, ", "))), nil
	}

	// 获取参数
	var args []string
	if rawArgs, ok := params.Arguments["args"].([]any); ok {
		for _, a := range rawArgs {
			args = append(args, fmt.Sprintf("%v", a))
		}
	}

	workDir, _ := params.Arguments["workdir"].(string)

	// 创建带超时的context
	execCtx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, command, args...)
	if workDir != "" {
		cmd.Dir = workDir
	}

	start := time.Now()
	output, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	var result strings.Builder
	result.WriteString(fmt.Sprintf("命令：%s %s\n", command, strings.Join(args, " ")))
	result.WriteString(fmt.Sprintf("工作目录：%s\n", workDir))
	result.WriteString(fmt.Sprintf("耗时：%v\n", elapsed))
	result.WriteString(fmt.Sprintf("退出码：%d\n\n", cmd.ProcessState.ExitCode()))

	if err != nil {
		if execCtx.Err() == context.DeadlineExceeded {
			result.WriteString("错误：命令执行超时\n")
		} else {
			result.WriteString(fmt.Sprintf("执行错误：%v\n", err))
		}
	}

	// 限制输出大小
	out := string(output)
	if len(out) > 10000 {
		out = out[:10000] + "\n... (输出已截断)"
	}
	result.WriteString("输出：\n")
	result.WriteString(out)

	isError := err != nil || cmd.ProcessState.ExitCode() != 0

	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(result.String())},
		IsError: isError,
	}, nil
}

// isCommandAllowed 检查命令是否在白名单中
func (t *Tool) isCommandAllowed(cmd string) bool {
	for _, allowed := range t.allowedCmds {
		if cmd == allowed {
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
