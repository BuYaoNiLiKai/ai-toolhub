package model

// 请求/响应 DTO

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Email    string `json:"email" binding:"required,email,max=128"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	User         *UserInfo `json:"user"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

// RefreshTokenRequest 刷新Token请求
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// CreateToolRequest 创建工具请求
type CreateToolRequest struct {
	Name        string           `json:"name" binding:"required,min=1,max=128"`
	DisplayName string           `json:"display_name" binding:"required,min=1,max=256"`
	Description string           `json:"description"`
	Category    string           `json:"category" binding:"required"`
	Config      *ToolConfigJSON  `json:"config"`
}

// UpdateToolRequest 更新工具请求
type UpdateToolRequest struct {
	DisplayName *string          `json:"display_name"`
	Description *string          `json:"description"`
	Category    *string          `json:"category"`
	Config      *ToolConfigJSON  `json:"config"`
	Enabled     *bool            `json:"enabled"`
}

// ToolListResponse 工具列表响应
type ToolListResponse struct {
	Total int64        `json:"total"`
	Items []ToolConfig `json:"items"`
}

// CallLogQuery 调用日志查询参数
type CallLogQuery struct {
	ToolName string `form:"tool_name"`
	UserID   *int64 `form:"user_id"`
	IsError  *bool  `form:"is_error"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

// CallLogListResponse 调用日志列表响应
type CallLogListResponse struct {
	Total int64     `json:"total"`
	Items []CallLog `json:"items"`
}

// StatsResponse 统计响应
type StatsResponse struct {
	TotalCalls     int64   `json:"total_calls"`
	ErrorCalls     int64   `json:"error_calls"`
	SuccessRate    float64 `json:"success_rate"`
	AvgDurationMs  float64 `json:"avg_duration_ms"`
	P99DurationMs  int     `json:"p99_duration_ms"`
	TotalTools     int64   `json:"total_tools"`
	ActiveTools    int64   `json:"active_tools"`
}

// APIResponse 统一API响应
type APIResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// PaginatedData 分页数据
type PaginatedData struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Items    any   `json:"items"`
}
