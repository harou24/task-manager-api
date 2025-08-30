package handlers

import (
	"errors"
	"net/http"
	"os"
	"sort"
	"strconv"
	"task-manager-api/internal/db"
	"task-manager-api/internal/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var Secret = []byte(os.Getenv("JWT_SECRET"))

type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func Login(store *db.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		user, err := store.GetUserByUsername(c.Request.Context(), req.Username)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		expiryHours, err := strconv.Atoi(os.Getenv("JWT_EXPIRY_HOURS"))
		if err != nil {
			expiryHours = 24 // Default to 24 hours
		}
		expirationTime := time.Now().Add(time.Duration(expiryHours) * time.Hour)
		claims := &Claims{
			UserID:   user.ID,
			Username: user.Username,
			Role:     user.Role,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(expirationTime),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString(Secret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate token"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": tokenString})
	}
}

func CreateTask(store *db.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Priority int `json:"priority" binding:"required,min=1"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		id, err := store.CreateTask(c.Request.Context(), req.Priority)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func RequestTasks(store *db.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		countStr := c.Query("count")
		count, _ := strconv.Atoi(countStr)
		if count <= 0 {
			count = 1
		}
		claims := c.MustGet("claims").(*Claims)
		taskIDs, err := store.AssignTasks(c.Request.Context(), claims.UserID, count)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"assigned_tasks": taskIDs})
	}
}

func CompleteTask(store *db.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var req struct {
			Result string `json:"result" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		claims := c.MustGet("claims").(*Claims)
		err = store.CompleteTask(c.Request.Context(), id, req.Result, claims.UserID, claims.Role == "admin")
		if err != nil {
			if errors.Is(err, errors.New("not assigned to you")) {
				c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "task completed"})
	}
}

func ValidateTask(store *db.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var req struct {
			Accepted bool `json:"accepted"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		err = store.ValidateTask(c.Request.Context(), id, req.Accepted)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "task validated"})
	}
}

func ListTasks(store *db.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		filters := models.TaskFilters{}
		filters.Status = c.Query("status")
		if assignedToStr := c.Query("assigned_to"); assignedToStr != "" {
			filters.AssignedTo, _ = strconv.Atoi(assignedToStr)
		}
		if priorityStr := c.Query("priority"); priorityStr != "" {
			filters.Priority, _ = strconv.Atoi(priorityStr)
		}
		tasks, err := store.ListTasks(c.Request.Context(), filters)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, tasks)
	}
}

func GetAssignmentPlan(store *db.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		pending, err := store.GetPendingTasks(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		workers, err := store.GetWorkers(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// Sort tasks: priority ASC, created_at ASC
		sort.Slice(pending, func(i, j int) bool {
			if pending[i].Priority == pending[j].Priority {
				return pending[i].CreatedAt.Before(pending[j].CreatedAt)
			}
			return pending[i].Priority < pending[j].Priority
		})
		// Simulate assignment: greedy, round-robin for fairness
		plan := make(map[int][]int) // workerID -> taskIDs
		workerIdx := 0
		numWorkers := len(workers)
		if numWorkers == 0 {
			c.JSON(http.StatusOK, plan)
			return
		}
		for _, task := range pending {
			startIdx := workerIdx
			for {
				w := &workers[workerIdx]
				if w.AvailableCapacity > 0 {
					plan[w.ID] = append(plan[w.ID], task.ID)
					w.AvailableCapacity--
					workerIdx = (workerIdx + 1) % numWorkers
					break
				}
				workerIdx = (workerIdx + 1) % numWorkers
				if workerIdx == startIdx {
					break // No available capacity
				}
			}
		}
		c.JSON(http.StatusOK, plan)
	}
}
