package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestConfig holds configuration for E2E tests
type TestConfig struct {
	BaseURL string
}

// LoginResponse represents the response from the /api/login endpoint
type LoginResponse struct {
	Token string `json:"token"`
}

// TaskResponse represents the response from the /api/tasks POST endpoint
type TaskResponse struct {
	ID int `json:"id"`
}

// Task represents a task in the /api/tasks GET response
type Task struct {
	ID         int       `json:"id"`
	Priority   int       `json:"priority"`
	Status     string    `json:"status"`
	AssignedTo int       `json:"assigned_to"`
	CreatedAt  time.Time `json:"created_at"`
	Result     string    `json:"result"`
}

// AssignmentPlanResponse represents the response from /api/assignment-plan
type AssignmentPlanResponse map[int][]int

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}

func TestE2E(t *testing.T) {
	// Load configuration
	baseURL := os.Getenv("API_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	config := TestConfig{BaseURL: baseURL}

	// Initialize HTTP client
	client := &http.Client{Timeout: 10 * time.Second}

	// Test cases
	t.Run("AdminWorkflow", func(t *testing.T) {
		// Login as admin
		adminToken := login(t, client, config, "admin", "password")

		// Create a task
		taskID := createTask(t, client, config, adminToken, 1)

		// List tasks (verify task exists)
		tasks := listTasks(t, client, config, adminToken, "?status=pending")
		assert.Len(t, tasks, 1, "Expected one pending task")
		assert.Equal(t, taskID, tasks[0].ID, "Task ID mismatch")
		assert.Equal(t, 1, tasks[0].Priority, "Task priority mismatch")
		assert.Equal(t, "pending", tasks[0].Status, "Task status mismatch")

		// Get assignment plan
		plan := getAssignmentPlan(t, client, config, adminToken)
		assert.Contains(t, plan, 2, "Expected worker ID 2 in assignment plan")
		assert.Contains(t, plan[2], taskID, "Expected task ID in worker's plan")

		// Login as worker
		workerToken := login(t, client, config, "worker", "password")

		// Worker requests tasks
		assignedTasks := requestTasks(t, client, config, workerToken, 1)
		assert.Contains(t, assignedTasks, taskID, "Expected task ID to be assigned")

		// Worker completes task
		completeTask(t, client, config, workerToken, taskID, "Task completed successfully")

		// List tasks (verify completed)
		tasks = listTasks(t, client, config, adminToken, "?status=completed")
		assert.Len(t, tasks, 1, "Expected one completed task")
		assert.Equal(t, taskID, tasks[0].ID, "Task ID mismatch")
		assert.Equal(t, "completed", tasks[0].Status, "Task status mismatch")

		// Admin validates task
		validateTask(t, client, config, adminToken, taskID, true)

		// List tasks (verify validated)
		tasks = listTasks(t, client, config, adminToken, "?status=validated")
		assert.Len(t, tasks, 1, "Expected one validated task")
		assert.Equal(t, taskID, tasks[0].ID, "Task ID mismatch")
		assert.Equal(t, "validated", tasks[0].Status, "Task status mismatch")
	})

	t.Run("UnauthorizedAccess", func(t *testing.T) {
		// Login as worker
		workerToken := login(t, client, config, "worker", "password")

		// Worker tries to create a task (should fail)
		reqBody, _ := json.Marshal(map[string]int{"priority": 2})
		req, _ := http.NewRequest("POST", config.BaseURL+"/api/tasks", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+workerToken)
		resp, err := client.Do(req)
		assert.NoError(t, err, "Failed to make request")
		defer resp.Body.Close()
		assert.Equal(t, http.StatusForbidden, resp.StatusCode, "Expected 403 Forbidden")
		var errResp ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		assert.Equal(t, "insufficient permissions", errResp.Error, "Expected insufficient permissions error")
	})

	t.Run("InvalidLogin", func(t *testing.T) {
		reqBody, _ := json.Marshal(map[string]string{
			"username": "admin",
			"password": "wrongpassword",
		})
		resp, err := client.Post(config.BaseURL+"/api/login", "application/json", bytes.NewBuffer(reqBody))
		assert.NoError(t, err, "Failed to make login request")
		defer resp.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected 401 Unauthorized")
		var errResp ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		assert.Equal(t, "invalid credentials", errResp.Error, "Expected invalid credentials error")
	})
}

// Helper functions
func login(t *testing.T, client *http.Client, config TestConfig, username, password string) string {
	reqBody, _ := json.Marshal(map[string]string{
		"username": username,
		"password": password,
	})
	resp, err := client.Post(config.BaseURL+"/api/login", "application/json", bytes.NewBuffer(reqBody))
	assert.NoError(t, err, "Failed to make login request")
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected 200 OK for login")
	var loginResp LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	assert.NoError(t, err, "Failed to decode login response")
	assert.NotEmpty(t, loginResp.Token, "Expected non-empty JWT token")
	return loginResp.Token
}

func createTask(t *testing.T, client *http.Client, config TestConfig, token string, priority int) int {
	reqBody, _ := json.Marshal(map[string]int{"priority": priority})
	req, _ := http.NewRequest("POST", config.BaseURL+"/api/tasks", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	assert.NoError(t, err, "Failed to make create task request")
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode, "Expected 201 Created")
	var taskResp TaskResponse
	err = json.NewDecoder(resp.Body).Decode(&taskResp)
	assert.NoError(t, err, "Failed to decode create task response")
	assert.NotZero(t, taskResp.ID, "Expected non-zero task ID")
	return taskResp.ID
}

func requestTasks(t *testing.T, client *http.Client, config TestConfig, token string, count int) []int {
	req, _ := http.NewRequest("GET", config.BaseURL+fmt.Sprintf("/api/tasks/request?count=%d", count), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	assert.NoError(t, err, "Failed to make request tasks request")
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected 200 OK")
	var respBody struct {
		AssignedTasks []int `json:"assigned_tasks"`
	}
	err = json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NoError(t, err, "Failed to decode request tasks response")
	return respBody.AssignedTasks
}

func completeTask(t *testing.T, client *http.Client, config TestConfig, token string, taskID int, result string) {
	reqBody, _ := json.Marshal(map[string]string{"result": result})
	req, _ := http.NewRequest("POST", config.BaseURL+fmt.Sprintf("/api/tasks/%d/complete", taskID), bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	assert.NoError(t, err, "Failed to make complete task request")
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected 200 OK")
	var respBody struct {
		Message string `json:"message"`
	}
	err = json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NoError(t, err, "Failed to decode complete task response")
	assert.Equal(t, "task completed", respBody.Message, "Expected task completed message")
}

func validateTask(t *testing.T, client *http.Client, config TestConfig, token string, taskID int, accepted bool) {
	reqBody, _ := json.Marshal(map[string]bool{"accepted": accepted})
	req, _ := http.NewRequest("POST", config.BaseURL+fmt.Sprintf("/api/tasks/%d/validate", taskID), bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	assert.NoError(t, err, "Failed to make validate task request")
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected 200 OK")
	var respBody struct {
		Message string `json:"message"`
	}
	err = json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NoError(t, err, "Failed to decode validate task response")
	assert.Equal(t, "task validated", respBody.Message, "Expected task validated message")
}

func listTasks(t *testing.T, client *http.Client, config TestConfig, token string, query string) []Task {
	req, _ := http.NewRequest("GET", config.BaseURL+"/api/tasks"+query, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	assert.NoError(t, err, "Failed to make list tasks request")
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected 200 OK")
	var tasks []Task
	err = json.NewDecoder(resp.Body).Decode(&tasks)
	assert.NoError(t, err, "Failed to decode list tasks response")
	return tasks
}

func getAssignmentPlan(t *testing.T, client *http.Client, config TestConfig, token string) AssignmentPlanResponse {
	req, _ := http.NewRequest("GET", config.BaseURL+"/api/assignment-plan", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	assert.NoError(t, err, "Failed to make assignment plan request")
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected 200 OK")
	var plan AssignmentPlanResponse
	err = json.NewDecoder(resp.Body).Decode(&plan)
	assert.NoError(t, err, "Failed to decode assignment plan response")
	return plan
}
