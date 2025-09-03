package domain

// QueueRepository defines the contract for message queue operations.
// It abstracts the underlying queue mechanism (e.g., AWS SQS, Kafka, etc.).
type QueueRepository interface {
	SendMessage(item *TodoItem) error
	ReceiveMessages() (*TodoItem, error)
}
