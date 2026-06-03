package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"todo-api/internal/models"
	"todo-api/internal/service"
)

type TodoHandler struct {
	service *service.TodoService
}

func NewTodoHandler(service *service.TodoService) *TodoHandler{
	return &TodoHandler{service:service}
}


func (h *TodoHandler) GetTodos(w http.ResponseWriter, r *http.Request){
	includeCompleted, _ := strconv.ParseBool(r.URL.Query().Get("include_completed"))
	todos:=h.service.GetTodos(includeCompleted)

	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(todos)
}

func (h *TodoHandler) CreateTodo(w http.ResponseWriter,r *http.Request){
	var input struct{
		Title string `json:"title"`
		DueDate string `json:"due_date"`
	}
	if err:=json.NewDecoder(r.Body).Decode(&input);err!=nil{
		http.Error(w,"invalid input",http.StatusBadRequest)
		return
	}

	importTime, err :=time.Parse(time.RFC3339,input.DueDate)
	if err!=nil{
		http.Error(w,"invalid date format",http.StatusBadRequest)
		return
	}


	newTodo:=h.service.CreateTodo(input.Title,importTime)

	w.Header().Set("Content-type","application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTodo)
}

func (h *TodoHandler) GetSingleTodo(w http.ResponseWriter, r *http.Request){
	id:=r.PathValue("id")
	todo,err:=h.service.GetByID(id)

	if err!=nil{
		http.Error(w,err.Error(),http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(todo)
}


func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request){
	id:=r.PathValue("id")
	var input struct{
		Title string `json:"title"`
		Completed bool `json:"completed"`
		DueDate string `json:"due_date"`
	}

	if err:=json.NewDecoder(r.Body).Decode(&input); err!=nil{
		http.Error(w,"invalid request Body",http.StatusBadRequest)
		return
	}

	importTime,err:=time.Parse(time.RFC3339,input.DueDate)
	if err!=nil{
		http.Error(w,"invalid date format",http.StatusBadRequest)
		return
	}

	updateTodo:=models.Todo{
		ID:id,
		Title:input.Title,
		Completed:input.Completed,
		DueDate:importTime,
	}

	err=h.service.UpdateTodo(updateTodo)
	if err!= nil{
		http.Error(w,err.Error(),http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(updateTodo)
}


func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := h.service.DeleteTodo(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
