package repository

import (
	"errors"

	"todo-api/internal/models"
)

type TodoRepository struct {
	todos []models.Todo
}

func NewTodoRepository() *TodoRepository {
	return &TodoRepository{
		todos: []models.Todo{},
	}
}

func (r *TodoRepository) GetAll() []models.Todo {
	return r.todos
}

func (r *TodoRepository) GetByID(id string) (models.Todo, error) {
	for _, t := range r.todos {
		if t.ID == id {
			return t, nil
		}
	}

	return models.Todo{}, errors.New("todo not found")
}

func (r *TodoRepository) Save(todo models.Todo) {
	r.todos = append(r.todos, todo)
}

func (r *TodoRepository) Update(updateTodo models.Todo) error {
	for i, t := range r.todos {
		if t.ID == updateTodo.ID {
			r.todos[i] = updateTodo
			return nil
		}
	}

	return errors.New("todo not found")
}

func (r *TodoRepository) Delete(id string) error {
	for i, t := range r.todos {
		if t.ID == id {
			r.todos = append(r.todos[:i], r.todos[i+1:]...)
			return nil
		}
	}

	return errors.New("todo not found")
}
