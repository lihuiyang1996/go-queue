package application

import (
	"database/sql"
)

// Application holds shared resources and dependencies used throughout the service.
// It centralizes environment configuration, database connection, and AWS SQS client.
type Application struct {
	Env   *Env
	Mysql *sql.DB
	SQS   *SQSClient
}

func NewApp() Application {
	env := LoadEnv()
	mysql := NewMySQL(env)
	sqsClient := NewSQSClient(env)

	app := Application{
		Env:   env,
		Mysql: mysql,
		SQS:   sqsClient,
	}
	return app
}

// For Consumer
type ConsumerApp struct {
	Env *Env
	SQS *SQSClient
}

func NewConsumerApp() ConsumerApp {
	env := LoadEnv()
	sqsClient := NewSQSClient(env)

	app := ConsumerApp{
		Env: env,
		SQS: sqsClient,
	}
	return app
}
