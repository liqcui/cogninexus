package gpu

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Repository handles database operations for GPU resources
type Repository struct {
	db     *database.PostgresClient
	logger *zap.Logger
}

// NewRepository creates a new GPU repository
func NewRepository(db *database.PostgresClient) *Repository {
	return &Repository{
		db:     db,
		logger: logger.Get().With(zap.String("component", "gpu-repository")),
	}
}

// CreateOrUpdateNode creates or updates a GPU node
func (r *Repository) CreateOrUpdateNode(ctx context.Context, node *GPUNode) error {
	labelsJSON, _ := json.Marshal(node.Labels)
	topologyJSON, _ := json.Marshal(node.Topology)
	metadataJSON, _ := json.Marshal(node.Metadata)

	query := `
		INSERT INTO gpu_nodes (name, gpu_count, gpu_model, driver_version, cuda_version,
		                       total_memory_gb, status, labels, topology, metadata, last_seen_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (name)
		DO UPDATE SET
			gpu_count = EXCLUDED.gpu_count,
			gpu_model = EXCLUDED.gpu_model,
			driver_version = EXCLUDED.driver_version,
			cuda_version = EXCLUDED.cuda_version,
			total_memory_gb = EXCLUDED.total_memory_gb,
			status = EXCLUDED.status,
			labels = EXCLUDED.labels,
			topology = EXCLUDED.topology,
			metadata = EXCLUDED.metadata,
			last_seen_at = EXCLUDED.last_seen_at,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`

	err := r.db.DB.QueryRowContext(
		ctx, query,
		node.Name, node.GPUCount, node.GPUModel, node.DriverVersion, node.CUDAVersion,
		node.TotalMemoryGB, node.Status, labelsJSON, topologyJSON, metadataJSON, time.Now(),
	).Scan(&node.ID, &node.CreatedAt, &node.UpdatedAt)

	if err != nil {
		r.logger.Error("Failed to create/update GPU node", zap.Error(err), zap.String("name", node.Name))
		return errors.Wrap(errors.ErrCodeInternal, "failed to create/update GPU node", err)
	}

	r.logger.Info("GPU node created/updated", zap.String("node_id", node.ID), zap.String("name", node.Name))
	return nil
}

// CreateOrUpdateGPU creates or updates a GPU device
func (r *Repository) CreateOrUpdateGPU(ctx context.Context, gpu *GPU) error {
	migDevicesJSON, _ := json.Marshal(gpu.MIGDevices)
	metadataJSON, _ := json.Marshal(gpu.Metadata)

	query := `
		INSERT INTO gpus (node_id, gpu_index, uuid, model, memory_gb, status,
		                  allocated_to_pod, allocated_to_tenant, mig_enabled, mig_devices, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (uuid)
		DO UPDATE SET
			node_id = EXCLUDED.node_id,
			gpu_index = EXCLUDED.gpu_index,
			model = EXCLUDED.model,
			memory_gb = EXCLUDED.memory_gb,
			status = EXCLUDED.status,
			allocated_to_pod = EXCLUDED.allocated_to_pod,
			allocated_to_tenant = EXCLUDED.allocated_to_tenant,
			mig_enabled = EXCLUDED.mig_enabled,
			mig_devices = EXCLUDED.mig_devices,
			metadata = EXCLUDED.metadata,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`

	err := r.db.DB.QueryRowContext(
		ctx, query,
		gpu.NodeID, gpu.GPUIndex, gpu.UUID, gpu.Model, gpu.MemoryGB, gpu.Status,
		gpu.AllocatedToPod, gpu.TenantID, gpu.MIGEnabled, migDevicesJSON, metadataJSON,
	).Scan(&gpu.ID, &gpu.CreatedAt, &gpu.UpdatedAt)

	if err != nil {
		r.logger.Error("Failed to create/update GPU", zap.Error(err), zap.String("uuid", gpu.UUID))
		return errors.Wrap(errors.ErrCodeInternal, "failed to create/update GPU", err)
	}

	return nil
}

// GetNodeByID retrieves a GPU node by ID
func (r *Repository) GetNodeByID(ctx context.Context, nodeID string) (*GPUNode, error) {
	query := `
		SELECT id, name, gpu_count, gpu_model, driver_version, cuda_version, total_memory_gb,
		       status, labels, topology, metadata, created_at, updated_at, last_seen_at
		FROM gpu_nodes
		WHERE id = $1
	`

	node := &GPUNode{}
	var labelsJSON, topologyJSON, metadataJSON []byte

	err := r.db.DB.QueryRowContext(ctx, query, nodeID).Scan(
		&node.ID, &node.Name, &node.GPUCount, &node.GPUModel, &node.DriverVersion,
		&node.CUDAVersion, &node.TotalMemoryGB, &node.Status, &labelsJSON,
		&topologyJSON, &metadataJSON, &node.CreatedAt, &node.UpdatedAt, &node.LastSeenAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.NotFound("GPU node")
	}
	if err != nil {
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to get GPU node", err)
	}

	if labelsJSON != nil {
		json.Unmarshal(labelsJSON, &node.Labels)
	}
	if topologyJSON != nil {
		json.Unmarshal(topologyJSON, &node.Topology)
	}
	if metadataJSON != nil {
		json.Unmarshal(metadataJSON, &node.Metadata)
	}

	return node, nil
}

// ListNodes lists GPU nodes with filters
func (r *Repository) ListNodes(ctx context.Context, status string, limit, offset int) ([]*GPUNode, int, error) {
	// Build query
	whereClause := ""
	args := []interface{}{}
	argCount := 0

	if status != "" {
		argCount++
		whereClause = fmt.Sprintf("WHERE status = $%d", argCount)
		args = append(args, status)
	}

	// Count query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM gpu_nodes %s", whereClause)
	var totalCount int
	err := r.db.DB.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, errors.Wrap(errors.ErrCodeInternal, "failed to count GPU nodes", err)
	}

	// Data query
	argCount++
	limitClause := fmt.Sprintf("LIMIT $%d", argCount)
	args = append(args, limit)

	argCount++
	offsetClause := fmt.Sprintf("OFFSET $%d", argCount)
	args = append(args, offset)

	query := fmt.Sprintf(`
		SELECT id, name, gpu_count, gpu_model, driver_version, cuda_version, total_memory_gb,
		       status, labels, topology, metadata, created_at, updated_at, last_seen_at
		FROM gpu_nodes
		%s
		ORDER BY created_at DESC
		%s %s
	`, whereClause, limitClause, offsetClause)

	rows, err := r.db.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, errors.Wrap(errors.ErrCodeInternal, "failed to list GPU nodes", err)
	}
	defer rows.Close()

	nodes := []*GPUNode{}
	for rows.Next() {
		node := &GPUNode{}
		var labelsJSON, topologyJSON, metadataJSON []byte

		err := rows.Scan(
			&node.ID, &node.Name, &node.GPUCount, &node.GPUModel, &node.DriverVersion,
			&node.CUDAVersion, &node.TotalMemoryGB, &node.Status, &labelsJSON,
			&topologyJSON, &metadataJSON, &node.CreatedAt, &node.UpdatedAt, &node.LastSeenAt,
		)
		if err != nil {
			r.logger.Error("Failed to scan GPU node", zap.Error(err))
			continue
		}

		if labelsJSON != nil {
			json.Unmarshal(labelsJSON, &node.Labels)
		}
		if topologyJSON != nil {
			json.Unmarshal(topologyJSON, &node.Topology)
		}
		if metadataJSON != nil {
			json.Unmarshal(metadataJSON, &node.Metadata)
		}

		nodes = append(nodes, node)
	}

	return nodes, totalCount, nil
}

// ListGPUs lists GPUs with filters
func (r *Repository) ListGPUs(ctx context.Context, nodeID, status, tenantID string, limit, offset int) ([]*GPU, int, error) {
	whereClauses := []string{}
	args := []interface{}{}
	argCount := 0

	if nodeID != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("node_id = $%d", argCount))
		args = append(args, nodeID)
	}
	if status != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", argCount))
		args = append(args, status)
	}
	if tenantID != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("allocated_to_tenant = $%d", argCount))
		args = append(args, tenantID)
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + whereClauses[0]
		for i := 1; i < len(whereClauses); i++ {
			whereClause += " AND " + whereClauses[i]
		}
	}

	// Count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM gpus %s", whereClause)
	var totalCount int
	err := r.db.DB.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, errors.Wrap(errors.ErrCodeInternal, "failed to count GPUs", err)
	}

	// Data
	argCount++
	args = append(args, limit)
	argCount++
	args = append(args, offset)

	query := fmt.Sprintf(`
		SELECT id, node_id, gpu_index, uuid, model, memory_gb, status,
		       allocated_to_pod, allocated_to_tenant, mig_enabled, mig_devices,
		       metadata, created_at, updated_at
		FROM gpus
		%s
		ORDER BY node_id, gpu_index
		LIMIT $%d OFFSET $%d
	`, whereClause, argCount-1, argCount)

	rows, err := r.db.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, errors.Wrap(errors.ErrCodeInternal, "failed to list GPUs", err)
	}
	defer rows.Close()

	gpus := []*GPU{}
	for rows.Next() {
		gpu := &GPU{}
		var migDevicesJSON, metadataJSON []byte
		var allocatedToPod, allocatedToTenant sql.NullString

		err := rows.Scan(
			&gpu.ID, &gpu.NodeID, &gpu.GPUIndex, &gpu.UUID, &gpu.Model, &gpu.MemoryGB,
			&gpu.Status, &allocatedToPod, &allocatedToTenant, &gpu.MIGEnabled,
			&migDevicesJSON, &metadataJSON, &gpu.CreatedAt, &gpu.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("Failed to scan GPU", zap.Error(err))
			continue
		}

		if allocatedToPod.Valid {
			gpu.AllocatedToPod = allocatedToPod.String
		}
		if allocatedToTenant.Valid {
			gpu.TenantID = allocatedToTenant.String
		}
		if migDevicesJSON != nil {
			json.Unmarshal(migDevicesJSON, &gpu.MIGDevices)
		}
		if metadataJSON != nil {
			json.Unmarshal(metadataJSON, &gpu.Metadata)
		}

		gpus = append(gpus, gpu)
	}

	return gpus, totalCount, nil
}

// AllocateGPUs marks GPUs as allocated
func (r *Repository) AllocateGPUs(ctx context.Context, gpuIDs []string, podName, tenantID string) error {
	query := `
		UPDATE gpus
		SET status = 'allocated',
		    allocated_to_pod = $1,
		    allocated_to_tenant = $2,
		    updated_at = NOW()
		WHERE id = ANY($3) AND status = 'available'
	`

	result, err := r.db.DB.ExecContext(ctx, query, podName, tenantID, gpuIDs)
	if err != nil {
		r.logger.Error("Failed to allocate GPUs", zap.Error(err))
		return errors.Wrap(errors.ErrCodeInternal, "failed to allocate GPUs", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if int(rowsAffected) != len(gpuIDs) {
		return errors.New(errors.ErrCodeGPUAllocationFailed,
			fmt.Sprintf("only %d of %d GPUs were allocated", rowsAffected, len(gpuIDs)))
	}

	r.logger.Info("GPUs allocated",
		zap.Strings("gpu_ids", gpuIDs),
		zap.String("pod", podName),
		zap.String("tenant", tenantID),
	)
	return nil
}

// ReleaseGPUs marks GPUs as available
func (r *Repository) ReleaseGPUs(ctx context.Context, gpuIDs []string) error {
	query := `
		UPDATE gpus
		SET status = 'available',
		    allocated_to_pod = NULL,
		    allocated_to_tenant = NULL,
		    updated_at = NOW()
		WHERE id = ANY($1)
	`

	_, err := r.db.DB.ExecContext(ctx, query, gpuIDs)
	if err != nil {
		r.logger.Error("Failed to release GPUs", zap.Error(err))
		return errors.Wrap(errors.ErrCodeInternal, "failed to release GPUs", err)
	}

	r.logger.Info("GPUs released", zap.Strings("gpu_ids", gpuIDs))
	return nil
}

// CreatePool creates a GPU pool
func (r *Repository) CreatePool(ctx context.Context, pool *GPUPool) error {
	gpuIDsJSON, _ := json.Marshal(pool.GPUIDs)
	labelsJSON, _ := json.Marshal(pool.Labels)
	metadataJSON, _ := json.Marshal(pool.Metadata)

	query := `
		INSERT INTO gpu_pools (name, tenant_id, gpu_ids, total_gpus, allocated_gpus, priority, labels, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	err := r.db.DB.QueryRowContext(
		ctx, query,
		pool.Name, pool.TenantID, gpuIDsJSON, pool.TotalGPUs, pool.AllocatedGPUs,
		pool.Priority, labelsJSON, metadataJSON,
	).Scan(&pool.ID, &pool.CreatedAt, &pool.UpdatedAt)

	if err != nil {
		r.logger.Error("Failed to create GPU pool", zap.Error(err))
		return errors.Wrap(errors.ErrCodeInternal, "failed to create GPU pool", err)
	}

	r.logger.Info("GPU pool created", zap.String("pool_id", pool.ID), zap.String("name", pool.Name))
	return nil
}

// GetAvailableGPUs finds available GPUs matching criteria
func (r *Repository) GetAvailableGPUs(ctx context.Context, count int, memoryGB int, tenantID string) ([]*GPU, error) {
	query := `
		SELECT id, node_id, gpu_index, uuid, model, memory_gb, status
		FROM gpus
		WHERE status = 'available'
		AND ($1 = 0 OR memory_gb >= $1)
		ORDER BY memory_gb DESC, node_id, gpu_index
		LIMIT $2
	`

	rows, err := r.db.DB.QueryContext(ctx, query, memoryGB, count)
	if err != nil {
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to find available GPUs", err)
	}
	defer rows.Close()

	gpus := []*GPU{}
	for rows.Next() {
		gpu := &GPU{}
		err := rows.Scan(&gpu.ID, &gpu.NodeID, &gpu.GPUIndex, &gpu.UUID, &gpu.Model, &gpu.MemoryGB, &gpu.Status)
		if err != nil {
			continue
		}
		gpus = append(gpus, gpu)
	}

	if len(gpus) < count {
		return nil, errors.InsufficientGPUs(count, len(gpus))
	}

	return gpus, nil
}
