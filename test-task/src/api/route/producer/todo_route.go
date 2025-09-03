package producer

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	"github.com/go-test-task/test-task/src/api/controller"
	"github.com/go-test-task/test-task/src/repository"
	"github.com/go-test-task/test-task/src/service"
	"time"
)

func NewTodoRouter(timeout time.Duration, db *sql.DB, group *gin.RouterGroup) {
	todoRepository := repository.NewMysqlRepository(db)
	td := controller.TodoController{
		TodoService: service.NewTodoService(todoRepository, timeout),
	}
	group.GET("/todo", td.GetLatestTodoItem)
}
