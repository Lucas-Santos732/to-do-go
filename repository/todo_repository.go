package repository

import (
	"TO-DO-GO/model"
	"database/sql"
	"fmt"
)

type TodoRepository struct {
	connection *sql.DB
}

func NewTodoRepository(connection *sql.DB) TodoRepository {
	return TodoRepository{
		connection: connection,
	}
}

func (tr *TodoRepository) GetTodos() ([]model.Todo, error) {
	query := "SELECT id, title, description, completed FROM todo"
	rows, err := tr.connection.Query(query)

	if err != nil {
		fmt.Println(err)
		return []model.Todo{}, err
	}
	var todoList []model.Todo
	var todoObj model.Todo

	for rows.Next() {
		err = rows.Scan(
			&todoObj.ID,
			&todoObj.Title,
			&todoObj.Description,
			&todoObj.Completed,
		)

		if err != nil {
			fmt.Println(err)
			return []model.Todo{}, err
		}

		todoList = append(todoList, todoObj)
	}
	rows.Close()

	return todoList, nil
}

func (tr *TodoRepository) CreateTodos(todo model.Todo) (int64, error) {
	var id int64

	query := `
		INSERT INTO todo (title, description, completed)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	err := tr.connection.QueryRow(query, todo.Title, todo.Description, todo.Completed).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}
