package usecase

import (
	"TO-DO-GO/model"
	"TO-DO-GO/repository"
)

type TodoUsecase struct {
	repository repository.TodoRepository
}

func NewTodoUseCase(repo repository.TodoRepository) TodoUsecase {
	return TodoUsecase{
		repository: repo,
	}
}

func (tu *TodoUsecase) GetTodos() ([]model.Todo, error) {
	return tu.repository.GetTodos()
}

func (tu *TodoUsecase) CreateTodos(todo model.Todo) (int64, error) {
	id, err := tu.repository.CreateTodos(todo)

	if err != nil {
		return 0, err
	}

	return id, nil
}
