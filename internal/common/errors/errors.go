package errors

import (
	"encoding/json"
	"fmt"
)

// ErrorCode 错误码
type ErrorCode int

const (
	// MCP 协议错误码 (遵循 JSON-RPC 2.0 规范)
	CodeParseError     ErrorCode = -32700
	CodeInvalidRequest ErrorCode = -32600
	CodeMethodNotFound ErrorCode = -32601
	CodeInvalidParams  ErrorCode = -32602
	CodeInternalError  ErrorCode = -32603

	// 自定义业务错误码
	CodeToolNotFound       ErrorCode = -32000
	CodeToolExecuteFailed  ErrorCode = -32001
	CodeUnauthorized       ErrorCode = -32002
	CodeRateLimitExceeded  ErrorCode = -32003
	CodeDatabaseError      ErrorCode = -32004
	CodeValidationError    ErrorCode = -32005
)

// AppError 应用错误
type AppError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Data    any       `json:"data,omitempty"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// New 创建新的应用错误
func New(code ErrorCode, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Newf 创建带格式化的应用错误
func Newf(code ErrorCode, format string, args ...any) *AppError {
	return &AppError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// WithData 附加数据
func (e *AppError) WithData(data any) *AppError {
	e.Data = data
	return e
}

// ToJSON 转换为JSON
func (e *AppError) ToJSON() []byte {
	b, _ := json.Marshal(e)
	return b
}

// 常用错误工厂函数
func ParseError(msg string) *AppError {
	return New(CodeParseError, msg)
}

func InvalidRequest(msg string) *AppError {
	return New(CodeInvalidRequest, msg)
}

func MethodNotFound(method string) *AppError {
	return Newf(CodeMethodNotFound, "method not found: %s", method)
}

func InvalidParams(msg string) *AppError {
	return New(CodeInvalidParams, msg)
}

func InternalError(msg string) *AppError {
	return New(CodeInternalError, msg)
}

func ToolNotFound(name string) *AppError {
	return Newf(CodeToolNotFound, "tool not found: %s", name)
}

func ToolExecuteFailed(name string, err error) *AppError {
	return Newf(CodeToolExecuteFailed, "tool %s execute failed: %v", name, err)
}

func Unauthorized(msg string) *AppError {
	return New(CodeUnauthorized, msg)
}

func RateLimitExceeded() *AppError {
	return New(CodeRateLimitExceeded, "rate limit exceeded")
}
