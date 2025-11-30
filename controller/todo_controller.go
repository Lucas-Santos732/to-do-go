package controller

import (
	"TO-DO-GO/model"
	"TO-DO-GO/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TodoController struct {
	todoUsecase usecase.TodoUsecase
}

func NewTodoController(usecase usecase.TodoUsecase) TodoController {
	return TodoController{
		todoUsecase: usecase,
	}
}

func (tc *TodoController) GetTodos(ctx *gin.Context) {
	todos, err := tc.todoUsecase.GetTodos()

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusOK, todos)
}

func (tc *TodoController) CreateTodos(ctx *gin.Context) {
	var todo model.Todo

	err := ctx.BindJSON(&todo)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}

	id, err := tc.todoUsecase.CreateTodos(todo)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"id": id})
}
