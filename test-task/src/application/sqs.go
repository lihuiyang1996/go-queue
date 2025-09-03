package application

import (
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// SQSClient wraps an AWS SQS client along with its queue URL.
// It provides a convenient structure to interact with a specific SQS queue.
type SQSClient struct {
	Client   *sqs.Client
	QueueUrl string
}

func NewSQSClient(env *Env) *SQSClient {
	cfg := aws.Config{
		Region: env.SqsRegion,
		EndpointResolverWithOptions: aws.EndpointResolverWithOptionsFunc(
			func(service, region string, _ ...interface{}) (aws.Endpoint, error) {
				return aws.Endpoint{
					URL:           env.SqsEndpoint, // LocalStack endpoint
					SigningRegion: env.SqsRegion,
				}, nil
			}),
		Credentials: aws.NewCredentialsCache(
			credentials.NewStaticCredentialsProvider("test", "test", ""),
		),
	}

	client := sqs.NewFromConfig(cfg)

	sqsClient := &SQSClient{Client: client, QueueUrl: env.SqsQueueURL}

	return sqsClient
}
