package service

import (
	"context"
	"fmt"
	"github.com/go-test-task/test-task/src/domain"
	"log"
	"time"
)

type CronProducerService struct {
	todoRepo  domain.TodoRepository
	queueRepo domain.QueueRepository
}

// TODO service layer can abstract in funture.
func NewCronProducerService(todoRepo domain.TodoRepository, queueRepo domain.QueueRepository) *CronProducerService {
	return &CronProducerService{todoRepo: todoRepo, queueRepo: queueRepo}
}

func (s *CronProducerService) DoProducerTask(ctx context.Context) error {
	item := &domain.TodoItem{
		Description: fmt.Sprintf("Auto-generated task at %s", time.Now().Format(time.RFC3339)),
		DueDate:     time.Now().Add(time.Hour),
	}
	// Insert item into MySQL database
	id, err := s.todoRepo.Create(ctx, item)
	if err != nil {
		log.Println("Failed to insert to DB:", err)
		return err
	}
	item.ID = int(id)

	// Send item to SQS
	err = s.queueRepo.SendMessage(item)
	if err != nil {
		log.Println("Failed to sendMessage to sqs:", err)
		return err
	}

	log.Println("Task executed and message sent:", item)
	return nil
}
