package repository

import (
	"context"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/model"

	"gorm.io/gorm"
)

// ToolRepo 工具仓库
type ToolRepo struct {
	db *gorm.DB
}

// NewToolRepo 创建工具仓库
func NewToolRepo(db *gorm.DB) *ToolRepo {
	return &ToolRepo{db: db}
}

// Create 创建工具
func (r *ToolRepo) Create(ctx context.Context, req *model.CreateToolRequest, userID int64) (*model.ToolConfig, error) {
	tool := &model.ToolConfig{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		Category:    req.Category,
		Config:      req.Config,
		Enabled:     true,
		CreatedBy:   &userID,
	}

	if err := r.db.WithContext(ctx).Create(tool).Error; err != nil {
		return nil, err
	}
	return tool, nil
}

// Update 更新工具
func (r *ToolRepo) Update(ctx context.Context, id int64, req *model.UpdateToolRequest) (*model.ToolConfig, error) {
	var tool model.ToolConfig
	if err := r.db.WithContext(ctx).First(&tool, id).Error; err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.DisplayName != nil {
		updates["display_name"] = *req.DisplayName
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.Config != nil {
		updates["config"] = req.Config
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}

	if err := r.db.WithContext(ctx).Model(&tool).Updates(updates).Error; err != nil {
		return nil, err
	}

	// 重新查询返回最新数据
	r.db.WithContext(ctx).First(&tool, id)
	return &tool, nil
}

// Delete 删除工具
func (r *ToolRepo) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.ToolConfig{}, id).Error
}

// FindByID 按ID查找
func (r *ToolRepo) FindByID(ctx context.Context, id int64) (*model.ToolConfig, error) {
	var tool model.ToolConfig
	err := r.db.WithContext(ctx).First(&tool, id).Error
	if err != nil {
		return nil, err
	}
	return &tool, nil
}

// FindByName 按名称查找
func (r *ToolRepo) FindByName(ctx context.Context, name string) (*model.ToolConfig, error) {
	var tool model.ToolConfig
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&tool).Error
	if err != nil {
		return nil, err
	}
	return &tool, nil
}

// List 工具列表
func (r *ToolRepo) List(ctx context.Context, category string, page, pageSize int) ([]model.ToolConfig, int64, error) {
	var tools []model.ToolConfig
	var total int64

	query := r.db.WithContext(ctx).Model(&model.ToolConfig{})
	if category != "" {
		query = query.Where("category = ?", category)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("id DESC").Find(&tools).Error
	return tools, total, err
}

// GetAllEnabled 获取所有启用的工具
func (r *ToolRepo) GetAllEnabled(ctx context.Context) ([]model.ToolConfig, error) {
	var tools []model.ToolConfig
	err := r.db.WithContext(ctx).Where("enabled = ?", true).Find(&tools).Error
	return tools, err
}
