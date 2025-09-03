# README

## 📌 Overview
This project is a **Golang + Gin** microservice that demonstrates how to integrate **MySQL** and **AWS SQS** in a **Producer–Consumer** architecture.  

It provides:
- **Health check API** (`/status`)  
- **Todo API** (`/todo`)  
- **Producer (Cron)**: periodically inserts a Todo into MySQL and sends it to SQS  
- **Consumer (Cron)**: periodically consumes messages from SQS  

---

## 🏗 Project Structure
```
.
├── main.go                  # Producer entry point
├── consumer_main.go         # Consumer entry point
├── app.go                   # Application dependency initialization
├── config.go                # Load environment variables (.env)
├── db.go                    # MySQL connection & schema init
├── sqs.go                   # AWS SQS client setup
│
├── api
│   ├── controller
│   │   └── todo_controller.go      # Todo controller
│   ├── route
│   │   ├── route.go                # Shared route definitions
│   │   ├── status_route.go         # GET /status
│   │   ├── todo_route.go           # GET /todo
│   │   ├── producer.go             # Producer routes setup
│   │   └── consumer.go             # Consumer routes setup
│
├── domain
│   ├── todo.go                     # TodoItem model & TodoRepository interface
│   ├── queue.go                    # QueueRepository interface
│   └── error_response.go           # ErrorResponse struct
│
├── repository
│   ├── todo_repository.go          # MySQL repository implementation
│   └── sqs_repository.go           # SQS repository implementation
│
├── service
│   ├── todo.go                     # TodoService
│   ├── cron_producer.go            # Cron producer service
│   └── cron_consumer.go            # Cron consumer service
```

---

## ⚙️ Features

### Health Check API
- `GET /status`  
  Returns service status, message, and current timestamp.

### Todo API
- `GET /todo`  
  Fetches the latest `TodoItem` from MySQL.

### Producer
- Cron job periodically:
  1. Inserts a new `TodoItem` into MySQL  
  2. Sends the `TodoItem` as a JSON message to SQS  

### Consumer
- Cron job periodically:
  1. Receives a message from SQS  
  2. Parses it into a `TodoItem`  
  3. Deletes the message after processing  

---

## 🛠 Environment Configuration

Create a `.env` file in the project root:

```env
APP_ENV=development
SERVER_ADDRESS=:3001
CONTEXT_TIMEOUT=5
CRON_TIME=10

DB_USERNAME=root
DB_PASSWORD=123456
DB_HOST=localhost:3306
DB_NAME=testdb

SQS_QUEUE_URL=http://localhost:4566/000000000000/test-queue
SQS_Region=us-east-1
SQS_Endpoint=http://localhost:4566
```

---

## 🚀 Getting Started

### Install dependencies
```bash
go mod tidy
```

### Start MySQL
```bash
docker run --name mysql   -e MYSQL_ROOT_PASSWORD=123456   -e MYSQL_DATABASE=testdb   -p 3306:3306 -d mysql:8
```

### Start LocalStack (SQS mock)
```bash
docker run --name localstack   -p 4566:4566   -e SERVICES=sqs localstack/localstack
```

### Run services

#### Producer
```bash
go run main.go
```

#### Consumer
```bash
go run consumer_main.go
```

---

## 📚 Dependencies
- [Gin](https://github.com/gin-gonic/gin) – Web framework  
- [MySQL Driver](https://github.com/go-sql-driver/mysql) – Database driver  
- [AWS SDK v2](https://github.com/aws/aws-sdk-go-v2) – SQS client  
- [Viper](https://github.com/spf13/viper) – Config management  

---

## ✅ Example Requests

### Health Check
```bash
curl http://localhost:3001/status
```

Response:
```json
{
  "status": "ok",
  "message": "Service is running",
  "time": "2025-09-03T16:30:00Z"
}
```

### Get Latest Todo
```bash
curl http://localhost:3001/todo
```

Response:
```json
{
  "id": 1,
  "description": "Auto-generated task at 2025-09-03T16:30:00Z",
  "due_date": "2025-09-03T17:30:00Z"
}
```
