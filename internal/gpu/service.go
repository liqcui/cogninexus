package gpu

import (
	"context"
	"database/sql"
	"fmt"
)

// GPUListItem 表示GPU列表项（用于前端显示）
type GPUListItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Model       string  `json:"model"`
	Memory      int     `json:"memory"`
	Status      string  `json:"status"`
	Utilization float64 `json:"utilization"`
	Temperature int     `json:"temperature"`
}

// GPUService GPU服务
type GPUService struct {
	db *sql.DB
}

// NewGPUService 创建GPU服务
func NewGPUService(db *sql.DB) *GPUService {
	return &GPUService{db: db}
}

// GetGPUNodes 获取所有GPU设备列表（用于前端显示）
func (s *GPUService) GetGPUNodes(ctx context.Context) ([]GPUListItem, error) {
	query := `
		SELECT
			g.id,
			COALESCE(n.name, 'Unknown') || '-GPU-' || g.gpu_index as name,
			COALESCE(g.model, 'Unknown') as model,
			COALESCE(g.memory_gb, 0) as memory,
			COALESCE(g.status, 'unknown') as status,
			0.0 as utilization,
			0 as temperature
		FROM gpus g
		LEFT JOIN gpu_nodes n ON g.node_id = n.id
		ORDER BY n.name, g.gpu_index
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query GPU nodes: %w", err)
	}
	defer rows.Close()

	var nodes []GPUListItem
	for rows.Next() {
		var node GPUListItem
		err := rows.Scan(
			&node.ID,
			&node.Name,
			&node.Model,
			&node.Memory,
			&node.Status,
			&node.Utilization,
			&node.Temperature,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan GPU node: %w", err)
		}
		nodes = append(nodes, node)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating GPU nodes: %w", err)
	}

	return nodes, nil
}

// GetGPUNodesByStatus 根据状态获取GPU设备列表
func (s *GPUService) GetGPUNodesByStatus(ctx context.Context, status string) ([]GPUListItem, error) {
	query := `
		SELECT
			g.id,
			COALESCE(n.name, 'Unknown') || '-GPU-' || g.gpu_index as name,
			COALESCE(g.model, 'Unknown') as model,
			COALESCE(g.memory_gb, 0) as memory,
			COALESCE(g.status, 'unknown') as status,
			0.0 as utilization,
			0 as temperature
		FROM gpus g
		LEFT JOIN gpu_nodes n ON g.node_id = n.id
		WHERE g.status = $1
		ORDER BY n.name, g.gpu_index
	`

	rows, err := s.db.QueryContext(ctx, query, status)
	if err != nil {
		return nil, fmt.Errorf("failed to query GPU nodes by status: %w", err)
	}
	defer rows.Close()

	var nodes []GPUListItem
	for rows.Next() {
		var node GPUListItem
		err := rows.Scan(
			&node.ID,
			&node.Name,
			&node.Model,
			&node.Memory,
			&node.Status,
			&node.Utilization,
			&node.Temperature,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan GPU node: %w", err)
		}
		nodes = append(nodes, node)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating GPU nodes: %w", err)
	}

	return nodes, nil
}
