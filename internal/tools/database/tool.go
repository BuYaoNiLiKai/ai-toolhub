package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"

	_ "github.com/lib/pq"
)

// Tool 数据库查询工具
type Tool struct {
	db *sql.DB
}

// New 创建数据库工具
func New(dsn string) (*Tool, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	// 连接池配置
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(3)

	return &Tool{db: db}, nil
}

// Definition 返回工具定义
func (t *Tool) Definition() protocol.Tool {
	return protocol.Tool{
		Name:        "database-query",
		Description: "执行SQL查询语句，支持SELECT查询和只读操作。返回格式化的查询结果。",
		InputSchema: protocol.InputSchema{
			Type: "object",
			Properties: map[string]protocol.PropertyDef{
				"query": {
					Type:        "string",
					Description: "要执行的SQL查询语句（仅支持SELECT和只读操作）",
				},
				"limit": {
					Type:        "number",
					Description: "返回结果的最大行数，默认100",
					Default:     100.0,
				},
			},
			Required: []string{"query"},
		},
	}
}

// Execute 执行数据库查询
func (t *Tool) Execute(ctx context.Context, params *protocol.CallToolParams) (*protocol.CallToolResult, error) {
	query, ok := params.Arguments["query"].(string)
	if !ok || query == "" {
		return &protocol.CallToolResult{
			Content: []protocol.ContentItem{protocol.NewTextContent("错误：请提供有效的SQL查询语句")},
			IsError: true,
		}, nil
	}

	// 安全检查：仅允许SELECT查询
	upperQuery := strings.ToUpper(strings.TrimSpace(query))
	if !strings.HasPrefix(upperQuery, "SELECT") &&
		!strings.HasPrefix(upperQuery, "SHOW") &&
		!strings.HasPrefix(upperQuery, "DESCRIBE") &&
		!strings.HasPrefix(upperQuery, "EXPLAIN") {
		return &protocol.CallToolResult{
			Content: []protocol.ContentItem{protocol.NewTextContent("错误：仅支持SELECT、SHOW、DESCRIBE、EXPLAIN等只读查询")},
			IsError: true,
		}, nil
	}

	// 获取limit
	limit := 100
	if l, ok := params.Arguments["limit"].(float64); ok && l > 0 {
		limit = int(l)
	}

	// 添加LIMIT
	if !strings.Contains(upperQuery, "LIMIT") && strings.HasPrefix(upperQuery, "SELECT") {
		query = fmt.Sprintf("%s LIMIT %d", query, limit)
	}

	rows, err := t.db.QueryContext(ctx, query)
	if err != nil {
		return &protocol.CallToolResult{
			Content: []protocol.ContentItem{protocol.NewTextContent(fmt.Sprintf("查询错误：%v", err))},
			IsError: true,
		}, nil
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		return &protocol.CallToolResult{
			Content: []protocol.ContentItem{protocol.NewTextContent(fmt.Sprintf("获取列名错误：%v", err))},
			IsError: true,
		}, nil
	}

	// 读取数据
	var result strings.Builder
	result.WriteString(fmt.Sprintf("查询结果（%d列）：\n", len(columns)))
	result.WriteString(strings.Join(columns, " | ") + "\n")
	result.WriteString(strings.Repeat("-", 50) + "\n")

	count := 0
	values := make([]any, len(columns))
	valuePtrs := make([]any, len(columns))
	for rows.Next() {
		for i := range columns {
			valuePtrs[i] = &values[i]
		}
		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		rowVals := make([]string, len(columns))
		for i, v := range values {
			switch val := v.(type) {
			case nil:
				rowVals[i] = "NULL"
			case []byte:
				rowVals[i] = string(val)
			default:
				rowVals[i] = fmt.Sprintf("%v", val)
			}
		}
		result.WriteString(strings.Join(rowVals, " | ") + "\n")
		count++
	}

	if err := rows.Err(); err != nil {
		return &protocol.CallToolResult{
			Content: []protocol.ContentItem{protocol.NewTextContent(fmt.Sprintf("读取结果错误：%v", err))},
			IsError: true,
		}, nil
	}

	result.WriteString(fmt.Sprintf("\n共 %d 行结果", count))

	return &protocol.CallToolResult{
		Content: []protocol.ContentItem{protocol.NewTextContent(result.String())},
	}, nil
}

// Close 关闭数据库连接
func (t *Tool) Close() error {
	return t.db.Close()
}
