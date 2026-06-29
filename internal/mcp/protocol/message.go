package protocol

import "encoding/json"

// JSONRPCVersion JSON-RPC 版本
const JSONRPCVersion = "2.0"

// MCP 协议版本
const MCPVersion = "2024-11-05"

// Message 基础 JSON-RPC 消息
type Message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *ErrorObject    `json:"error,omitempty"`
}

// ErrorObject JSON-RPC 错误对象
type ErrorObject struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// NewRequest 创建请求消息
func NewRequest(id any, method string, params any) (*Message, error) {
	var rawParams json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		rawParams = data
	}

	return &Message{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Method:  method,
		Params:  rawParams,
	}, nil
}

// NewResponse 创建响应消息
func NewResponse(id any, result any) (*Message, error) {
	var rawResult json.RawMessage
	if result != nil {
		data, err := json.Marshal(result)
		if err != nil {
			return nil, err
		}
		rawResult = data
	}

	return &Message{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Result:  rawResult,
	}, nil
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(id any, code int, message string, data any) *Message {
	return &Message{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Error: &ErrorObject{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
}

// NewNotification 创建通知（无ID，不需要响应）
func NewNotification(method string, params any) (*Message, error) {
	var rawParams json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		rawParams = data
	}

	return &Message{
		JSONRPC: JSONRPCVersion,
		Method:  method,
		Params:  rawParams,
	}, nil
}

// IsNotification 判断是否为通知（无ID）
func (m *Message) IsNotification() bool {
	return m.ID == nil
}

// IsRequest 判断是否为请求
func (m *Message) IsRequest() bool {
	return m.ID != nil && m.Method != ""
}

// IsResponse 判断是否为响应
func (m *Message) IsResponse() bool {
	return m.ID != nil && m.Method == ""
}

// Marshal 序列化消息
func (m *Message) Marshal() ([]byte, error) {
	return json.Marshal(m)
}

// UnmarshalMessage 反序列化消息
func UnmarshalMessage(data []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}
