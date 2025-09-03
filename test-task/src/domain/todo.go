package domain

import (
	"context"
	"time"
)

// Model
type TodoItem struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date"`
}

// TodoRepository defines the contract for data persistence operations on TodoItems.
// Implementations can vary (e.g., MySQL, in-memory, mock, etc.).
type TodoRepository interface {
	Create(c context.Context, todo *TodoItem) (int64, error)
	GetLatest(c context.Context) (*TodoItem, error)
}
