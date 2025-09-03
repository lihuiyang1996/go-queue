package consumer

import (
	"github.com/gin-gonic/gin"
	"github.com/go-test-task/test-task/src/api/route"
	"time"
)

func Setup(timeout time.Duration, gin *gin.Engine) {
	publicRouter := gin.Group("")
	// All Public APIs
	route.NewStatusRouter(publicRouter)

	// protectedRouter := gin.Group("")
	// Middleware to verify AccessToken
	// All Private APIs
}
