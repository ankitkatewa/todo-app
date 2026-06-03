package main

import(
	"fmt"
	"net/http"
	"todo-api/internal/handler"
	"todo-api/internal/repository"
	"todo-api/internal/service"

)

func main(){
	repo:=repository.NewTodoRepository()
	svc:=service.NewTodoService(repo)
	h:=handler.NewTodoHandler(svc)

	http.HandleFunc("GET /todos",h.GetTodos)
	http.HandleFunc("POST /todos",h.CreateTodo)
	http.HandleFunc("GET /todos/{id}", h.GetSingleTodo)  
	http.HandleFunc("PUT /todos/{id}", h.UpdateTodo)     
	http.HandleFunc("DELETE /todos/{id}", h.DeleteTodo)

	fmt.Println("server started at http://localhost:8989")
	http.ListenAndServe(":8989",nil)

}