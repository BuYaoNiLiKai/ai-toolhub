package handler

import (
	"net/http"
	"strconv"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/model"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/service"

	"github.com/gin-gonic/gin"
)

// ToolHandler 工具处理器
type ToolHandler struct {
	toolService *service.ToolService
}

// NewToolHandler 创建工具处理器
func NewToolHandler(toolService *service.ToolService) *ToolHandler {
	return &ToolHandler{toolService: toolService}
}

// Create 创建工具
// @Summary 创建工具
// @Tags Tools
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.CreateToolRequest true "工具信息"
// @Success 201 {object} model.APIResponse
// @Router /api/tools [post]
func (h *ToolHandler) Create(c *gin.Context) {
	var req model.CreateToolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    400,
			Message: "参数错误: " + err.Error(),
		})
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, model.APIResponse{
			Code:    401,
			Message: "用户信息缺失",
		})
		return
	}
	userID, ok := userIDVal.(int64)
	if !ok {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    500,
			Message: "用户ID类型错误",
		})
		return
	}
	tool, err := h.toolService.Create(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, model.APIResponse{
		Code:    201,
		Message: "工具创建成功",
		Data:    tool,
	})
}

// Update 更新工具
// @Summary 更新工具
// @Tags Tools
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "工具ID"
// @Param request body model.UpdateToolRequest true "更新信息"
// @Success 200 {object} model.APIResponse
// @Router /api/tools/{id} [put]
func (h *ToolHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    400,
			Message: "无效的工具ID",
		})
		return
	}

	var req model.UpdateToolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    400,
			Message: "参数错误: " + err.Error(),
		})
		return
	}

	tool, err := h.toolService.Update(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    200,
		Message: "工具更新成功",
		Data:    tool,
	})
}

// Delete 删除工具
// @Summary 删除工具
// @Tags Tools
// @Security BearerAuth
// @Param id path int true "工具ID"
// @Success 200 {object} model.APIResponse
// @Router /api/tools/{id} [delete]
func (h *ToolHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    400,
			Message: "无效的工具ID",
		})
		return
	}

	if err := h.toolService.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    200,
		Message: "工具删除成功",
	})
}

// GetByID 获取工具详情
// @Summary 获取工具详情
// @Tags Tools
// @Security BearerAuth
// @Param id path int true "工具ID"
// @Success 200 {object} model.APIResponse
// @Router /api/tools/{id} [get]
func (h *ToolHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    400,
			Message: "无效的工具ID",
		})
		return
	}

	tool, err := h.toolService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{
			Code:    404,
			Message: "工具不存在",
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    200,
		Message: "success",
		Data:    tool,
	})
}

// List 工具列表
// @Summary 工具列表
// @Tags Tools
// @Security BearerAuth
// @Param category query string false "分类"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} model.APIResponse
// @Router /api/tools [get]
func (h *ToolHandler) List(c *gin.Context) {
	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	resp, err := h.toolService.List(c.Request.Context(), category, page, pageSize)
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
