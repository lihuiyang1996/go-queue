package main

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-test-task/test-task/src/api/route/producer"
	"github.com/go-test-task/test-task/src/application"
	"github.com/go-test-task/test-task/src/repository"
	"github.com/go-test-task/test-task/src/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	// Create a cancellable context to control lifecycle
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize dependencies (e.g., DB, SQS client, config)
	app := application.NewApp()
	defer application.CloseMysqlDBConnection(app.Mysql)

	// Init Route
	webGin := gin.Default()
	timeout := time.Duration(app.Env.ContextTimeout) * time.Second
	producer.Setup(timeout, app.Mysql, webGin)

	// Listen for OS interrupt signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)

	todoRepo := repository.NewMysqlRepository(app.Mysql)
	sqsRepo := repository.NewSqsRepository(app.SQS)
	cronService := service.NewCronProducerService(todoRepo, sqsRepo)

	go startCronJob(ctx, app.Env.CronTime, cronService)

	server := &http.Server{
		Addr:    app.Env.ServerAddress, // Typically ":3001" - the actual Go app listens on this port
		Handler: webGin,                // Gin HTTP handler
	}

	go func() {
		// Log the full path of request routing:
		// Host (localhost:3333) -> Docker mapped to container:3000 -> gin proxy forwards to :3001
		fmt.Println("[INFO] Server will be reachable via:")
		fmt.Println("[INFO] Host        : http://localhost:3333")
		fmt.Println("[INFO] Container   : :3000 (exposed by Docker)")
		fmt.Println("[INFO] Gin forwards to internal app on", app.Env.ServerAddress)

		// Start the HTTP server on app.Env.ServerAddress (likely :3001)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[ERROR] HTTP server failed to shutdown gracefully: %v", err)
		}
	}()

	// Block until an interrupt signal is received
	<-sigChan
	fmt.Println("\nInterrupt signal received. Cleaning up resources...")

	cancel()

	ctxShutdown, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(ctxShutdown); err != nil {
		fmt.Println("Failed to shutdown HTTP server:", err)
	}

	fmt.Println("Shutdown complete")
}

// startCronJob runs a scheduled task to:
// 1. Insert a TodoItem into the Mysql
// 2. Send the item as a message to the SQS queue
func startCronJob(ctx context.Context, cronTime int, cronService *service.CronProducerService) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("cronJob panic:", r)
		}
	}()

	ticker := time.NewTicker(time.Duration(cronTime) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("CronJob quit")
			return
		case <-ticker.C:
			err := cronService.DoProducerTask(ctx)
			if err != nil {
				fmt.Println("Failed to do cron task:", err)
			}
		}
	}
}
