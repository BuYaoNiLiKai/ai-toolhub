package handler

import (
	"net/http"
	"strconv"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/model"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/service"

	"github.com/gin-gonic/gin"
)

// CallLogHandler 调用日志处理器
type CallLogHandler struct {
	callLogService *service.CallLogService
}

// NewCallLogHandler 创建调用日志处理器
func NewCallLogHandler(callLogService *service.CallLogService) *CallLogHandler {
	return &CallLogHandler{callLogService: callLogService}
}

// List 日志列表
// @Summary 调用日志列表
// @Tags Logs
// @Security BearerAuth
// @Param tool_name query string false "工具名称"
// @Param user_id query int false "用户ID"
// @Param is_error query bool false "是否错误"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} model.APIResponse
// @Router /api/logs [get]
func (h *CallLogHandler) List(c *gin.Context) {
	query := &model.CallLogQuery{
		ToolName: c.Query("tool_name"),
	}

	if uid := c.Query("user_id"); uid != "" {
		id, err := strconv.ParseInt(uid, 10, 64)
		if err == nil {
			query.UserID = &id
		}
	}

	if errStr := c.Query("is_error"); errStr != "" {
		isErr := errStr == "true"
		query.IsError = &isErr
	}

	query.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	query.PageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 20
	}

	resp, err := h.callLogService.List(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    200,
		Message: "success",
		Data:    resp,
	})
}

// Stats 获取统计数据
// @Summary 获取统计数据
// @Tags Logs
// @Security BearerAuth
// @Success 200 {object} model.APIResponse
// @Router /api/stats [get]
func (h *CallLogHandler) Stats(c *gin.Context) {
	stats, err := h.callLogService.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    200,
		Message: "success",
		Data:    stats,
	})
}
