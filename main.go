package main

import (
	"log"
	"net/http"

	"github.com/VladErmolovich/task-manager-api/database"
	"github.com/VladErmolovich/task-manager-api/handlers"
	"github.com/gorilla/mux"
)

func main() {
	if err := database.InitDB(); err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	}
	defer database.CloseDB()

	r := mux.NewRouter()

	r.Use(loggingMiddleware)

	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/tasks", handlers.GetAllTasks).Methods("GET")
	api.HandleFunc("/tasks", handlers.CreateTask).Methods("POST")
	api.HandleFunc("/tasks/{id}", handlers.GetTask).Methods("GET")
	api.HandleFunc("/tasks/{id}", handlers.UpdateTask).Methods("PUT")
	api.HandleFunc("/tasks/{id}", handlers.DeleteTask).Methods("DELETE")

	r.HandleFunc("/health", healthCheck).Methods("GET")

	r.HandleFunc("/", homeHandler).Methods("GET")

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.RequestURI)
		next.ServeHTTP(w, r)
	})
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{
		"message": "Task Manager API",
		"version": "1.0.0",
		"endpoints": {
			"GET /api/v1/tasks": "Получить все задачи",
			"GET /api/v1/tasks/{id}": "Получить задачу по ID",
			"POST /api/v1/tasks": "Создать новую задачу",
			"PUT /api/v1/tasks/{id}": "Обновить задачу",
			"DELETE /api/v1/tasks/{id}": "Удалить задачу",
			"GET /health": "Проверка состояния сервера"
		}
	}`))
}
