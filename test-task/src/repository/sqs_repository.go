package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/go-test-task/test-task/src/application"
	"github.com/go-test-task/test-task/src/domain"
	"log"
)

type sqsRepository struct {
	sqsClient *application.SQSClient
}

func NewSqsRepository(sqsClient *application.SQSClient) domain.QueueRepository {
	return &sqsRepository{
		sqsClient: sqsClient,
	}
}

func (s *sqsRepository) SendMessage(item *domain.TodoItem) error {
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.sqsClient.Client.SendMessage(context.TODO(), &sqs.SendMessageInput{
		QueueUrl:    aws.String(s.sqsClient.QueueUrl),
		MessageBody: aws.String(string(data)),
	})
	if err != nil {
		log.Println("Failed to send SQS message:", err)
		return err
	}
	return nil
}

func (s *sqsRepository) ReceiveMessages() (*domain.TodoItem, error) {
	resp, err := s.sqsClient.Client.ReceiveMessage(context.TODO(), &sqs.ReceiveMessageInput{
		QueueUrl:            &s.sqsClient.QueueUrl,
		MaxNumberOfMessages: 1, // Limit to one message
	})
	if err != nil {
		log.Println("SQS receive error:", err)
		return nil, err
	}

	// If no messages received, return an error
	if len(resp.Messages) == 0 {
		return nil, fmt.Errorf("no messages received")
	}

	msg := resp.Messages[0]

	// Unmarshal the JSON body into a TodoItem struct
	var item domain.TodoItem
	err = json.Unmarshal([]byte(*msg.Body), &item)
	if err != nil {
		log.Println("Failed to parse message body:", err)
		return nil, err
	}

	// Delete the message from the queue after successful processing
	_, err = s.sqsClient.Client.DeleteMessage(context.TODO(), &sqs.DeleteMessageInput{
		QueueUrl:      &s.sqsClient.QueueUrl,
		ReceiptHandle: msg.ReceiptHandle,
	})
	if err != nil {
		log.Println("Failed to delete message:", err)
		//TODO some logic to handle?
	}

	return &item, nil
}
