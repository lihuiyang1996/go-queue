package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/go-test-task/test-task/src/domain"
	"github.com/go-test-task/test-task/src/service"
	"net/http"
)

// TodoController It acts as a bridge between HTTP layer and the Service layer.
type TodoController struct {
	TodoService *service.TodoService
}

func (tc *TodoController) GetLatestTodoItem(c *gin.Context) {
	todo, err := tc.TodoService.GetLatestTodoItem(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, todo)
}
