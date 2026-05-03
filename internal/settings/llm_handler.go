package settings

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

// LLMHandler handles LLM configuration API
type LLMHandler struct {
	db *sql.DB
}

// NewLLMHandler creates a new LLM handler
func NewLLMHandler(db *sql.DB) *LLMHandler {
	return &LLMHandler{
		db: db,
	}
}

// LLMProviderConfig represents an LLM provider configuration
type LLMProviderConfig struct {
	ID                    string  `json:"id" db:"id"`
	Name                  string  `json:"name" db:"name" binding:"required"`
	Provider              string  `json:"provider" db:"provider" binding:"required,oneof=openai anthropic deepseek local"`
	Model                 string  `json:"model" db:"model" binding:"required"`
	APIKey                *string `json:"api_key,omitempty" db:"api_key"`
	BaseURL               *string `json:"base_url,omitempty" db:"base_url"`
	Temperature           float64 `json:"temperature" db:"temperature"`
	MaxTokens             int     `json:"max_tokens" db:"max_tokens"`
	Timeout               int     `json:"timeout" db:"timeout"`
	Enabled               bool    `json:"enabled" db:"enabled"`
	IsDefault             bool    `json:"is_default" db:"is_default"`
	Description           *string `json:"description,omitempty" db:"description"`
	EstimatedResponseTime *string `json:"estimated_response_time,omitempty" db:"estimated_response_time"`
}

// ListProvidersResponse response for listing providers
type ListProvidersResponse struct {
	Providers []LLMProviderConfig `json:"providers"`
}

// ListProviders lists all LLM provider configurations
// @Summary List all LLM providers
// @Description Get all configured LLM providers
// @Tags Settings
// @Produce json
// @Success 200 {object} ListProvidersResponse
// @Router /api/v1/settings/llm-providers [get]
func (h *LLMHandler) ListProviders(c *gin.Context) {
	query := `
		SELECT id, name, provider, model, api_key, base_url, temperature,
		       max_tokens, timeout, enabled, is_default, description, estimated_response_time
		FROM llm_providers
		ORDER BY is_default DESC, name ASC
	`

	rows, err := h.db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to query providers: " + err.Error(),
		})
		return
	}
	defer rows.Close()

	var providers []LLMProviderConfig
	for rows.Next() {
		var p LLMProviderConfig
		err := rows.Scan(
			&p.ID, &p.Name, &p.Provider, &p.Model, &p.APIKey, &p.BaseURL,
			&p.Temperature, &p.MaxTokens, &p.Timeout, &p.Enabled, &p.IsDefault,
			&p.Description, &p.EstimatedResponseTime,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to scan provider: " + err.Error(),
			})
			return
		}
		providers = append(providers, p)
	}

	if providers == nil {
		providers = []LLMProviderConfig{}
	}

	c.JSON(http.StatusOK, ListProvidersResponse{
		Providers: providers,
	})
}

// GetProvider gets a specific LLM provider configuration
// @Summary Get LLM provider
// @Description Get a specific LLM provider configuration by ID
// @Tags Settings
// @Produce json
// @Param id path string true "Provider ID"
// @Success 200 {object} LLMProviderConfig
// @Router /api/v1/settings/llm-providers/{id} [get]
func (h *LLMHandler) GetProvider(c *gin.Context) {
	id := c.Param("id")

	query := `
		SELECT id, name, provider, model, api_key, base_url, temperature,
		       max_tokens, timeout, enabled, is_default, description, estimated_response_time
		FROM llm_providers
		WHERE id = $1
	`

	var p LLMProviderConfig
	err := h.db.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.Provider, &p.Model, &p.APIKey, &p.BaseURL,
		&p.Temperature, &p.MaxTokens, &p.Timeout, &p.Enabled, &p.IsDefault,
		&p.Description, &p.EstimatedResponseTime,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Provider not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get provider: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, p)
}

// CreateProvider creates a new LLM provider configuration
// @Summary Create LLM provider
// @Description Create a new LLM provider configuration
// @Tags Settings
// @Accept json
// @Produce json
// @Param provider body LLMProviderConfig true "Provider configuration"
// @Success 201 {object} LLMProviderConfig
// @Router /api/v1/settings/llm-providers [post]
func (h *LLMHandler) CreateProvider(c *gin.Context) {
	var req LLMProviderConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Generate ID if not provided
	if req.ID == "" {
		req.ID = generateProviderID(req.Provider, req.Model)
	}

	query := `
		INSERT INTO llm_providers
		(id, name, provider, model, api_key, base_url, temperature, max_tokens, timeout,
		 enabled, is_default, description, estimated_response_time)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, name, provider, model, api_key, base_url, temperature,
		          max_tokens, timeout, enabled, is_default, description, estimated_response_time
	`

	var p LLMProviderConfig
	err := h.db.QueryRow(
		query,
		req.ID, req.Name, req.Provider, req.Model, req.APIKey, req.BaseURL,
		req.Temperature, req.MaxTokens, req.Timeout, req.Enabled, false,
		req.Description, req.EstimatedResponseTime,
	).Scan(
		&p.ID, &p.Name, &p.Provider, &p.Model, &p.APIKey, &p.BaseURL,
		&p.Temperature, &p.MaxTokens, &p.Timeout, &p.Enabled, &p.IsDefault,
		&p.Description, &p.EstimatedResponseTime,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create provider: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, p)
}

// UpdateProvider updates an existing LLM provider configuration
// @Summary Update LLM provider
// @Description Update an existing LLM provider configuration
// @Tags Settings
// @Accept json
// @Produce json
// @Param id path string true "Provider ID"
// @Param provider body LLMProviderConfig true "Provider configuration"
// @Success 200 {object} LLMProviderConfig
// @Router /api/v1/settings/llm-providers/{id} [put]
func (h *LLMHandler) UpdateProvider(c *gin.Context) {
	id := c.Param("id")

	var req LLMProviderConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	query := `
		UPDATE llm_providers
		SET name = $2, provider = $3, model = $4, api_key = $5, base_url = $6,
		    temperature = $7, max_tokens = $8, timeout = $9, enabled = $10,
		    description = $11, estimated_response_time = $12,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING id, name, provider, model, api_key, base_url, temperature,
		          max_tokens, timeout, enabled, is_default, description, estimated_response_time
	`

	var p LLMProviderConfig
	err := h.db.QueryRow(
		query,
		id, req.Name, req.Provider, req.Model, req.APIKey, req.BaseURL,
		req.Temperature, req.MaxTokens, req.Timeout, req.Enabled,
		req.Description, req.EstimatedResponseTime,
	).Scan(
		&p.ID, &p.Name, &p.Provider, &p.Model, &p.APIKey, &p.BaseURL,
		&p.Temperature, &p.MaxTokens, &p.Timeout, &p.Enabled, &p.IsDefault,
		&p.Description, &p.EstimatedResponseTime,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Provider not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update provider: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, p)
}

// DeleteProvider deletes an LLM provider configuration
// @Summary Delete LLM provider
// @Description Delete an LLM provider configuration
// @Tags Settings
// @Param id path string true "Provider ID"
// @Success 204
// @Router /api/v1/settings/llm-providers/{id} [delete]
func (h *LLMHandler) DeleteProvider(c *gin.Context) {
	id := c.Param("id")

	// Check if this is the default provider
	var isDefault bool
	err := h.db.QueryRow("SELECT is_default FROM llm_providers WHERE id = $1", id).Scan(&isDefault)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Provider not found",
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to check provider: " + err.Error(),
		})
		return
	}

	if isDefault {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Cannot delete default provider",
		})
		return
	}

	query := "DELETE FROM llm_providers WHERE id = $1"
	result, err := h.db.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete provider: " + err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Provider not found",
		})
		return
	}

	c.Status(http.StatusNoContent)
}

// SetDefaultProvider sets a provider as the default
// @Summary Set default LLM provider
// @Description Set a provider as the default provider
// @Tags Settings
// @Param id path string true "Provider ID"
// @Success 200 {object} LLMProviderConfig
// @Router /api/v1/settings/llm-providers/{id}/set-default [post]
func (h *LLMHandler) SetDefaultProvider(c *gin.Context) {
	id := c.Param("id")

	tx, err := h.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to start transaction: " + err.Error(),
		})
		return
	}
	defer tx.Rollback()

	// Unset current default
	_, err = tx.Exec("UPDATE llm_providers SET is_default = false WHERE is_default = true")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to unset current default: " + err.Error(),
		})
		return
	}

	// Set new default
	query := `
		UPDATE llm_providers
		SET is_default = true, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING id, name, provider, model, api_key, base_url, temperature,
		          max_tokens, timeout, enabled, is_default, description, estimated_response_time
	`

	var p LLMProviderConfig
	err = tx.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.Provider, &p.Model, &p.APIKey, &p.BaseURL,
		&p.Temperature, &p.MaxTokens, &p.Timeout, &p.Enabled, &p.IsDefault,
		&p.Description, &p.EstimatedResponseTime,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Provider not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to set default provider: " + err.Error(),
		})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to commit transaction: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, p)
}

// generateProviderID generates a unique provider ID
func generateProviderID(provider, model string) string {
	return provider + "-" + model
}
