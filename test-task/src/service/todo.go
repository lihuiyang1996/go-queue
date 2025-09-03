package service

import (
	"context"
	"github.com/go-test-task/test-task/src/domain"
	"time"
)

// TodoService provides business logic for handling item.
type TodoService struct {
	todoRepository domain.TodoRepository
	contextTimeout time.Duration
}

// TODO service layer can abstract in funture.
func NewTodoService(todoRepository domain.TodoRepository, timeout time.Duration) *TodoService {
	return &TodoService{
		todoRepository: todoRepository,
		contextTimeout: timeout,
	}
}

func (ts *TodoService) GetLatestTodoItem(c context.Context) (*domain.TodoItem, error) {
	ctx, cancel := context.WithTimeout(c, ts.contextTimeout)
	defer cancel()
	return ts.todoRepository.GetLatest(ctx)
}
