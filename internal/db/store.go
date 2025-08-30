package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"task-manager-api/internal/models"
	"time"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	user := &models.User{}
	err := s.db.QueryRowContext(ctx, "SELECT id, username, password_hash, role, capacity FROM users WHERE username = $1", username).
		Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role, &user.Capacity)
	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	}
	return user, err
}

func (s *Store) CreateTask(ctx context.Context, priority int) (int, error) {
	var id int
	err := s.db.QueryRowContext(ctx, "INSERT INTO tasks (priority) VALUES ($1) RETURNING id", priority).Scan(&id)
	return id, err
}

func (s *Store) AssignTasks(ctx context.Context, userID, count int) ([]int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var currentInProgress int
	err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE assigned_to = $1 AND status = 'in_progress'", userID).Scan(&currentInProgress)
	if err != nil {
		return nil, err
	}
	var capacity int
	err = tx.QueryRowContext(ctx, "SELECT capacity FROM users WHERE id = $1", userID).Scan(&capacity)
	if err != nil {
		return nil, err
	}
	available := capacity - currentInProgress
	if count > available {
		count = available
	}
	if count <= 0 {
		return []int{}, nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM tasks
		WHERE status = 'pending'
		ORDER BY priority ASC, created_at ASC
		LIMIT $1 FOR UPDATE SKIP LOCKED
	`, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var taskIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		taskIDs = append(taskIDs, id)
	}
	for _, id := range taskIDs {
		_, err := tx.ExecContext(ctx, "UPDATE tasks SET status = 'in_progress', assigned_to = $1 WHERE id = $2", userID, id)
		if err != nil {
			return nil, err
		}
	}
	return taskIDs, tx.Commit()
}

func (s *Store) CompleteTask(ctx context.Context, id int, result string, userID int, isAdmin bool) error {
	var assignedTo sql.NullInt32
	err := s.db.QueryRowContext(ctx, "SELECT assigned_to FROM tasks WHERE id = $1 AND status = 'in_progress'", id).Scan(&assignedTo)
	if err == sql.ErrNoRows {
		return errors.New("task not in progress or not found")
	}
	if err != nil {
		return err
	}
	if !isAdmin && (!assignedTo.Valid || int(assignedTo.Int32) != userID) {
		return errors.New("not assigned to you")
	}
	_, err = s.db.ExecContext(ctx, "UPDATE tasks SET status = 'completed', result = $1 WHERE id = $2", result, id)
	return err
}

func (s *Store) ValidateTask(ctx context.Context, id int, accepted bool) error {
	if accepted {
		_, err := s.db.ExecContext(ctx, "UPDATE tasks SET status = 'validated' WHERE id = $1 AND status = 'completed'", id)
		return err
	}
	_, err := s.db.ExecContext(ctx, "UPDATE tasks SET status = 'pending', assigned_to = NULL, result = NULL WHERE id = $1 AND status = 'completed'", id)
	return err
}

func (s *Store) ListTasks(ctx context.Context, filters models.TaskFilters) ([]models.Task, error) {
	query := "SELECT id, priority, status, assigned_to, created_at, result FROM tasks WHERE 1=1"
	args := []interface{}{}
	argIdx := 1
	if filters.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, filters.Status)
		argIdx++
	}
	if filters.AssignedTo != 0 {
		query += fmt.Sprintf(" AND assigned_to = $%d", argIdx)
		args = append(args, filters.AssignedTo)
		argIdx++
	}
	if filters.Priority != 0 {
		query += fmt.Sprintf(" AND priority = $%d", argIdx)
		args = append(args, filters.Priority)
		argIdx++
	}
	query += " ORDER BY priority ASC, created_at ASC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		var assignedTo sql.NullInt32
		var result sql.NullString
		var createdAt time.Time
		err := rows.Scan(&t.ID, &t.Priority, &t.Status, &assignedTo, &createdAt, &result)
		if err != nil {
			return nil, err
		}
		if assignedTo.Valid {
			t.AssignedTo = int(assignedTo.Int32)
		}
		t.Result = result.String
		t.CreatedAt = createdAt
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (s *Store) GetPendingTasks(ctx context.Context) ([]models.Task, error) {
	return s.ListTasks(ctx, models.TaskFilters{Status: "pending"})
}

func (s *Store) GetWorkers(ctx context.Context) ([]models.User, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, capacity FROM users WHERE role = 'worker'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var workers []models.User
	for rows.Next() {
		var w models.User
		err := rows.Scan(&w.ID, &w.Capacity)
		if err != nil {
			return nil, err
		}
		var count int
		err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE assigned_to = $1 AND status = 'in_progress'", w.ID).Scan(&count)
		if err != nil {
			return nil, err
		}
		w.AvailableCapacity = w.Capacity - count
		workers = append(workers, w)
	}
	return workers, nil
}
