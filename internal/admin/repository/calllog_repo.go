package repository

import (
	"context"
	"encoding/json"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/model"

	"gorm.io/gorm"
)

// CallLogRepo 调用日志仓库
type CallLogRepo struct {
	db *gorm.DB
}

// NewCallLogRepo 创建调用日志仓库
func NewCallLogRepo(db *gorm.DB) *CallLogRepo {
	return &CallLogRepo{db: db}
}

// Create 创建调用日志
func (r *CallLogRepo) Create(ctx context.Context, toolName string, userID *int64, params any, result any, isError bool, durationMs int) error {
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		paramsJSON = []byte("{}")
	}
	resultStr := ""
	if result != nil {
		resultBytes, err := json.Marshal(result)
		if err != nil {
			resultStr = "{}"
		} else {
			resultStr = string(resultBytes)
		}
	}

	log := &model.CallLog{
		ToolName:   toolName,
		UserID:     userID,
		Params:     string(paramsJSON),
		Result:     resultStr,
		IsError:    isError,
		DurationMs: durationMs,
	}

	return r.db.WithContext(ctx).Create(log).Error
}

// List 查询日志列表
func (r *CallLogRepo) List(ctx context.Context, query *model.CallLogQuery) ([]model.CallLog, int64, error) {
	var logs []model.CallLog
	var total int64

	dbQuery := r.db.WithContext(ctx).Model(&model.CallLog{})

	if query.ToolName != "" {
		dbQuery = dbQuery.Where("tool_name = ?", query.ToolName)
	}
	if query.UserID != nil {
		dbQuery = dbQuery.Where("user_id = ?", *query.UserID)
	}
	if query.IsError != nil {
		dbQuery = dbQuery.Where("is_error = ?", *query.IsError)
	}

	dbQuery.Count(&total)

	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	err := dbQuery.Offset(offset).Limit(pageSize).Order("id DESC").Find(&logs).Error
	return logs, total, err
}

// GetStats 获取统计数据
func (r *CallLogRepo) GetStats(ctx context.Context) (*model.StatsResponse, error) {
	stats := &model.StatsResponse{}

	// 总调用次数
	r.db.WithContext(ctx).Model(&model.CallLog{}).Count(&stats.TotalCalls)

	// 错误次数
	r.db.WithContext(ctx).Model(&model.CallLog{}).Where("is_error = ?", true).Count(&stats.ErrorCalls)

	// 成功率
	if stats.TotalCalls > 0 {
		stats.SuccessRate = float64(stats.TotalCalls-stats.ErrorCalls) / float64(stats.TotalCalls) * 100
	}

	// 平均耗时
	var avgResult struct{ Avg float64 }
	r.db.WithContext(ctx).Model(&model.CallLog{}).Select("AVG(duration_ms) as avg").Scan(&avgResult)
	stats.AvgDurationMs = avgResult.Avg

	// P99耗时：取所有调用记录按 duration_ms 降序排列，取第99百分位
	var durations []int
	r.db.WithContext(ctx).Model(&model.CallLog{}).
		Select("duration_ms").
		Order("duration_ms DESC").
		Find(&durations)

	if len(durations) > 0 {
		// P99 = 升序排列后第 (len * 99 / 100) 位置的值
		// durations 是降序排列，所以 P99 对应第 (len - len*99/100 - 1) 位置
		p99Idx := len(durations) - len(durations)*99/100 - 1
		if p99Idx < 0 {
			p99Idx = 0
		}
		if p99Idx >= len(durations) {
			p99Idx = len(durations) - 1
		}
		stats.P99DurationMs = durations[p99Idx]
	}

	// 工具数量
	r.db.WithContext(ctx).Model(&model.ToolConfig{}).Count(&stats.TotalTools)
	r.db.WithContext(ctx).Model(&model.ToolConfig{}).Where("enabled = ?", true).Count(&stats.ActiveTools)

	return stats, nil
}
