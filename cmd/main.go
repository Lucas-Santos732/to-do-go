package main

import (
	"TO-DO-GO/controller"
	"TO-DO-GO/db"
	"TO-DO-GO/repository"
	"TO-DO-GO/usecase"

	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()

	dbConnection, err := db.ConnectDB()
	if err != nil {
		panic(err)
	}

	//Camada de repository
	TodoRepository := repository.NewTodoRepository(dbConnection)
	//Camada usecase
	TodoUsecase := usecase.NewTodoUseCase(TodoRepository)
	//Camada de controllers
	TodoController := controller.NewTodoController(TodoUsecase)

	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	server.GET("/todos", TodoController.GetTodos)
	server.POST("/todos", TodoController.CreateTodos)
	//server.GET("/product/:productId", ProductController.GetProductById)

	server.Run(":8000")

}
