package service

import (
	"github.com/go-test-task/test-task/src/domain"
	"log"
)

type CronConsumerService struct {
	queueRepo domain.QueueRepository
}

// TODO service layer can abstract in funture.
func NewCronConsumerService(queueRepo domain.QueueRepository) *CronConsumerService {
	return &CronConsumerService{queueRepo: queueRepo}
}

func (s *CronConsumerService) DoConsumerTask() (*domain.TodoItem, error) {
	todo, err := s.queueRepo.ReceiveMessages()
	if err != nil {
		log.Println("Failed to receiveMessage from sqs:", err)
		return nil, err
	}
	return todo, nil
}
