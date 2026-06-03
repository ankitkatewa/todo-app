package service

import (
	"fmt"
	"sort"
	"time"
	"todo-api/internal/models"
	"todo-api/internal/repository"
)

type TodoService struct {
	repo *repository.TodoRepository
}

func NewTodoService(repo *repository.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}
func (s *TodoService) GetTodos(includeCompleted bool) []models.Todo {
	allTodos := s.repo.GetAll()
	var result []models.Todo

	for _, t := range allTodos {
		if !t.Completed || includeCompleted {
			result = append(result, t)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].DueDate.Before(result[j].DueDate)
	})

	if result == nil {
		return []models.Todo{}
	}
	return result
}

func (s *TodoService) CreateTodo(title string, dueDate time.Time) models.Todo {
	newTodo := models.Todo{
		ID:        fmt.Sprintf("%d", len(s.repo.GetAll())+1),
		Title:     title,
		Completed: false,
		DueDate:   dueDate,
	}

	s.repo.Save(newTodo)
	return newTodo
}

func (s *TodoService) GetByID(id string) (models.Todo, error) {
	return s.repo.GetByID(id)
}

func (s *TodoService) UpdateTodo(todo models.Todo) error {
	return s.repo.Update(todo)
}

func (s *TodoService) DeleteTodo(id string) error {
	return s.repo.Delete(id)
}
