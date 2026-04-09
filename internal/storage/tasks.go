package storage

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("task not found")

type Task struct {
	ID          int64
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
}

type TaskStore struct {
	db *pgxpool.Pool
}

func NewTaskStore(db *pgxpool.Pool) *TaskStore {
	return &TaskStore{db: db}
}

func (s *TaskStore) Create(ctx context.Context, title, description string) (Task, error) {
	var t Task
	err := s.db.QueryRow(ctx,
		`INSERT INTO tasks (title, description) VALUES ($1, $2)
		 RETURNING id, title, description, status, created_at`,
		title, description,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	return t, err
}

func (s *TaskStore) Get(ctx context.Context, id int64) (Task, error) {
	var t Task
	err := s.db.QueryRow(ctx,
		`SELECT id, title, description, status, created_at FROM tasks WHERE id = $1`, id,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (s *TaskStore) List(ctx context.Context, statusFilter string) ([]Task, error) {
	query := `SELECT id, title, description, status, created_at FROM tasks`
	var args []any

	if statusFilter != "" {
		query += ` WHERE status = $1`
		args = append(args, statusFilter)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (s *TaskStore) UpdateStatus(ctx context.Context, id int64, status string) (Task, error) {
	var t Task
	err := s.db.QueryRow(ctx,
		`UPDATE tasks SET status = $1 WHERE id = $2
		 RETURNING id, title, description, status, created_at`,
		status, id,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (s *TaskStore) Delete(ctx context.Context, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
