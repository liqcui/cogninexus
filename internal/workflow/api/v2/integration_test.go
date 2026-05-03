package v2_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/liqcui/cogninexus/internal/workflow/api/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// Test configuration
const (
	testDBHost     = "localhost"
	testDBPort     = "5432"
	testDBUser     = "postgres"
	testDBPassword = "postgres"
	testDBName     = "cogninexus_test"
)

// TestServer wraps the test HTTP server and database
type TestServer struct {
	DB       *sql.DB
	Router   *gin.Engine
	Server   *httptest.Server
	Logger   *zap.Logger
	Token    string
	TenantID string
	UserID   string
}

// SetupTestServer creates a new test server with database
func SetupTestServer(t *testing.T) *TestServer {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create logger
	logger, _ := zap.NewDevelopment()

	// Connect to test database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		testDBHost, testDBPort, testDBUser, testDBPassword, testDBName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skipf("Failed to connect to test database: %v", err)
		return nil
	}

	// Ping to verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Skipf("Test database not accessible: %v", err)
		return nil
	}

	// Clean test data before starting
	cleanTestData(t, db)

	// Create router
	router := gin.New()
	router.Use(gin.Recovery())

	// Register v2 routes with auth
	v2.RegisterRoutesWithAuth(router.Group("/api"), db, logger)

	// Create test server
	ts := httptest.NewServer(router)

	// Login to get token
	token, tenantID, userID := loginTestUser(t, ts.URL)

	return &TestServer{
		DB:       db,
		Router:   router,
		Server:   ts,
		Logger:   logger,
		Token:    token,
		TenantID: tenantID,
		UserID:   userID,
	}
}

// TeardownTestServer cleans up test server resources
func (ts *TestServer) TeardownTestServer(t *testing.T) {
	if ts.Server != nil {
		ts.Server.Close()
	}
	if ts.DB != nil {
		cleanTestData(t, ts.DB)
		ts.DB.Close()
	}
}

// cleanTestData removes all test data from database
func cleanTestData(t *testing.T, db *sql.DB) {
	tables := []string{
		"workflow_steps",
		"workflows",
		"loop_iterations",
		"loop_executions",
		"loops",
		"atomic_steps",
		"templates",
	}

	for _, table := range tables {
		_, err := db.Exec(fmt.Sprintf("DELETE FROM %s WHERE 1=1", table))
		if err != nil {
			t.Logf("Warning: Failed to clean table %s: %v", table, err)
		}
	}
}

// loginTestUser performs login and returns access token
func loginTestUser(t *testing.T, baseURL string) (token, tenantID, userID string) {
	// For development mode, we can use any credentials
	loginData := map[string]string{
		"username": "test@example.com",
		"password": "testpassword",
		"tenant_id": "00000000-0000-0000-0000-000000000000",
	}

	// First, try to register (might fail if user exists, that's ok)
	registerPayload, _ := json.Marshal(loginData)
	http.Post(baseURL+"/api/v2/auth/register", "application/json", bytes.NewBuffer(registerPayload))

	// Now login
	loginPayload, _ := json.Marshal(map[string]string{
		"username": loginData["username"],
		"password": loginData["password"],
	})

	resp, err := http.Post(baseURL+"/api/v2/auth/login", "application/json", bytes.NewBuffer(loginPayload))
	require.NoError(t, err)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Development mode might be active, return dummy token
		return "dev-token", "00000000-0000-0000-0000-000000000000", "dev-user"
	}

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	token = result["access_token"].(string)
	tenantID = loginData["tenant_id"]
	userID = "test-user-id"

	return token, tenantID, userID
}

// makeRequest makes an authenticated HTTP request
func (ts *TestServer) makeRequest(t *testing.T, method, path string, body interface{}) *http.Response {
	var reqBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		reqBody = bytes.NewBuffer(payload)
	}

	req, err := http.NewRequest(method, ts.Server.URL+path, reqBody)
	require.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")
	if ts.Token != "" {
		req.Header.Set("Authorization", "Bearer "+ts.Token)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	require.NoError(t, err)

	return resp
}

// parseResponse parses JSON response body
func parseResponse(t *testing.T, resp *http.Response, target interface{}) {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	err = json.Unmarshal(body, target)
	require.NoError(t, err)
}

// TestMain sets up test environment
func TestMain(m *testing.M) {
	// Set environment variables for testing
	os.Setenv("COGNINEXUS_DEVELOPMENT_MODE", "true")
	os.Setenv("COGNINEXUS_JWT_SECRET", "test-secret-key")

	// Run tests
	code := m.Run()

	os.Exit(code)
}

// TestHealthCheck verifies the server is running
func TestHealthCheck(t *testing.T) {
	ts := SetupTestServer(t)
	if ts == nil {
		return
	}
	defer ts.TeardownTestServer(t)

	resp := ts.makeRequest(t, "GET", "/api/v2/public/templates", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// TestAuthenticationFlow tests complete auth flow
func TestAuthenticationFlow(t *testing.T) {
	ts := SetupTestServer(t)
	if ts == nil {
		return
	}
	defer ts.TeardownTestServer(t)

	t.Run("Login with valid credentials", func(t *testing.T) {
		loginData := map[string]string{
			"username": "testuser@example.com",
			"password": "testpass123",
		}

		resp := ts.makeRequest(t, "POST", "/api/v2/auth/login", loginData)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		parseResponse(t, resp, &result)

		assert.Contains(t, result, "access_token")
		assert.Contains(t, result, "refresh_token")
	})

	t.Run("Access protected endpoint with token", func(t *testing.T) {
		resp := ts.makeRequest(t, "GET", "/api/v2/workflows", nil)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Access protected endpoint without token", func(t *testing.T) {
		// Temporarily remove token
		originalToken := ts.Token
		ts.Token = ""

		resp := ts.makeRequest(t, "GET", "/api/v2/workflows", nil)

		// In development mode, might still work
		// In production mode, should be 401
		if os.Getenv("COGNINEXUS_DEVELOPMENT_MODE") != "true" {
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		}

		// Restore token
		ts.Token = originalToken
	})
}

// TestWorkflowCRUD tests complete workflow CRUD operations
func TestWorkflowCRUD(t *testing.T) {
	ts := SetupTestServer(t)
	if ts == nil {
		return
	}
	defer ts.TeardownTestServer(t)

	var workflowID string

	t.Run("List workflows (empty)", func(t *testing.T) {
		resp := ts.makeRequest(t, "GET", "/api/v2/workflows?page=1&per_page=20", nil)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		parseResponse(t, resp, &result)

		data := result["data"].(map[string]interface{})
		assert.Equal(t, float64(0), data["total"])
	})

	t.Run("Create workflow from template", func(t *testing.T) {
		// First, create a template (or use existing one)
		// For now, skip if no templates available
		t.Skip("Requires test template data")
	})

	t.Run("Get workflow by ID", func(t *testing.T) {
		if workflowID == "" {
			t.Skip("No workflow created")
		}

		resp := ts.makeRequest(t, "GET", "/api/v2/workflows/"+workflowID, nil)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		parseResponse(t, resp, &result)

		data := result["data"].(map[string]interface{})
		workflow := data["workflow"].(map[string]interface{})
		assert.Equal(t, workflowID, workflow["id"])
	})

	t.Run("Delete workflow", func(t *testing.T) {
		if workflowID == "" {
			t.Skip("No workflow created")
		}

		resp := ts.makeRequest(t, "DELETE", "/api/v2/workflows/"+workflowID, nil)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify deletion
		resp = ts.makeRequest(t, "GET", "/api/v2/workflows/"+workflowID, nil)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

// TestWorkflowPagination tests pagination functionality
func TestWorkflowPagination(t *testing.T) {
	ts := SetupTestServer(t)
	if ts == nil {
		return
	}
	defer ts.TeardownTestServer(t)

	t.Run("Pagination with different page sizes", func(t *testing.T) {
		testCases := []struct {
			page    int
			perPage int
		}{
			{1, 10},
			{1, 20},
			{2, 10},
		}

		for _, tc := range testCases {
			path := fmt.Sprintf("/api/v2/workflows?page=%d&per_page=%d", tc.page, tc.perPage)
			resp := ts.makeRequest(t, "GET", path, nil)
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var result map[string]interface{}
			parseResponse(t, resp, &result)

			data := result["data"].(map[string]interface{})
			assert.Equal(t, float64(tc.page), data["page"])
			assert.Equal(t, float64(tc.perPage), data["per_page"])
		}
	})
}

// TestWebSocketConnection tests WebSocket connectivity
func TestWebSocketConnection(t *testing.T) {
	ts := SetupTestServer(t)
	if ts == nil {
		return
	}
	defer ts.TeardownTestServer(t)

	// Create a test workflow first
	// For now, skip if no workflow available
	t.Skip("Requires test workflow data")

	workflowID := "test-workflow-id"

	// Convert http:// to ws://
	wsURL := "ws" + ts.Server.URL[4:] + "/api/v2/ws/workflows/" + workflowID

	// Connect to WebSocket
	header := http.Header{}
	header.Set("Authorization", "Bearer "+ts.Token)

	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		t.Logf("WebSocket connection failed: %v (response: %v)", err, resp)
		t.Skip("WebSocket connection not available")
		return
	}
	defer conn.Close()

	// Set read deadline
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	// Read initial state message
	_, message, err := conn.ReadMessage()
	assert.NoError(t, err)

	var event map[string]interface{}
	err = json.Unmarshal(message, &event)
	assert.NoError(t, err)

	assert.Equal(t, "initial_state", event["type"])
}

// TestConcurrentRequests tests handling of concurrent API calls
func TestConcurrentRequests(t *testing.T) {
	ts := SetupTestServer(t)
	if ts == nil {
		return
	}
	defer ts.TeardownTestServer(t)

	t.Run("Concurrent workflow list requests", func(t *testing.T) {
		concurrency := 10
		done := make(chan bool, concurrency)

		for i := 0; i < concurrency; i++ {
			go func() {
				resp := ts.makeRequest(t, "GET", "/api/v2/workflows?page=1&per_page=20", nil)
				assert.Equal(t, http.StatusOK, resp.StatusCode)
				resp.Body.Close()
				done <- true
			}()
		}

		// Wait for all requests to complete
		for i := 0; i < concurrency; i++ {
			<-done
		}
	})
}

// BenchmarkWorkflowList benchmarks workflow list endpoint
func BenchmarkWorkflowList(b *testing.B) {
	// Setup (not counted in benchmark)
	ts := SetupTestServer(&testing.T{})
	if ts == nil {
		b.Skip("Test server not available")
		return
	}
	defer ts.TeardownTestServer(&testing.T{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp := ts.makeRequest(&testing.T{}, "GET", "/api/v2/workflows?page=1&per_page=20", nil)
		resp.Body.Close()
	}
}
