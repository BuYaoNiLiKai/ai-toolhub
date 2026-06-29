package service

import (
	"context"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/model"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/repository"
)

// ToolService 工具服务
type ToolService struct {
	toolRepo *repository.ToolRepo
}

// NewToolService 创建工具服务
func NewToolService(toolRepo *repository.ToolRepo) *ToolService {
	return &ToolService{toolRepo: toolRepo}
}

// Create 创建工具
func (s *ToolService) Create(ctx context.Context, req *model.CreateToolRequest, userID int64) (*model.ToolConfig, error) {
	return s.toolRepo.Create(ctx, req, userID)
}

// Update 更新工具
func (s *ToolService) Update(ctx context.Context, id int64, req *model.UpdateToolRequest) (*model.ToolConfig, error) {
	return s.toolRepo.Update(ctx, id, req)
}

// Delete 删除工具
func (s *ToolService) Delete(ctx context.Context, id int64) error {
	return s.toolRepo.Delete(ctx, id)
}

// GetByID 按ID获取
func (s *ToolService) GetByID(ctx context.Context, id int64) (*model.ToolConfig, error) {
	return s.toolRepo.FindByID(ctx, id)
}

// List 工具列表
func (s *ToolService) List(ctx context.Context, category string, page, pageSize int) (*model.ToolListResponse, error) {
	tools, total, err := s.toolRepo.List(ctx, category, page, pageSize)
	if err != nil {
		return nil, err
	}

	return &model.ToolListResponse{
		Total: total,
		Items: tools,
	}, nil
}

// GetAllEnabled 获取所有启用的工具
func (s *ToolService) GetAllEnabled(ctx context.Context) ([]model.ToolConfig, error) {
	return s.toolRepo.GetAllEnabled(ctx)
}
