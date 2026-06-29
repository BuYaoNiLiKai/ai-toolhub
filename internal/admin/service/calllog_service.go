package service

import (
	"context"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/model"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/repository"
)

// CallLogService 调用日志服务
type CallLogService struct {
	callLogRepo *repository.CallLogRepo
}

// NewCallLogService 创建调用日志服务
func NewCallLogService(callLogRepo *repository.CallLogRepo) *CallLogService {
	return &CallLogService{callLogRepo: callLogRepo}
}

// List 查询日志列表
func (s *CallLogService) List(ctx context.Context, query *model.CallLogQuery) (*model.CallLogListResponse, error) {
	logs, total, err := s.callLogRepo.List(ctx, query)
	if err != nil {
		return nil, err
	}

	return &model.CallLogListResponse{
		Total: total,
		Items: logs,
	}, nil
}

// GetStats 获取统计数据
func (s *CallLogService) GetStats(ctx context.Context) (*model.StatsResponse, error) {
	return s.callLogRepo.GetStats(ctx)
}

// LogCall 记录一次工具调用
func (s *CallLogService) LogCall(ctx context.Context, toolName string, userID *int64, params any, result any, isError bool, durationMs int) {
	// 异步记录，不阻塞主流程
	go func() {
		_ = s.callLogRepo.Create(context.Background(), toolName, userID, params, result, isError, durationMs)
	}()
}
