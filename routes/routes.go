package routes

import (
	"go-mysql-cors/handler"
	// "go-mysql-cors/middleware"

	"github.com/gorilla/mux"
)

func SetupRoutes(r *mux.Router) {
	api := r.PathPrefix("/api").Subrouter()
	// api.Use(middleware.CORSMiddleware)

	api.HandleFunc("/users/{id}", handler.GetUserByID).Methods("GET")
	api.HandleFunc("/users", handler.GetAllUsers).Methods("GET")
	api.HandleFunc("/users", handler.CreateUser).Methods("POST")
	api.HandleFunc("/users/{id}", handler.UpdateUser).Methods("PUT")
	api.HandleFunc("/users/{id}", handler.DeleteUser).Methods("DELETE")
}
