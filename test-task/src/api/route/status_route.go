package route

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

func NewStatusRouter(group *gin.RouterGroup) {
	group.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Service is running",
			"time":    time.Now().Format(time.RFC3339),
		})
	})
}
