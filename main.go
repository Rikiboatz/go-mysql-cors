package main

import (
	"fmt"
	"go-mysql-cors/database"
	"go-mysql-cors/routes"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	// Initialize database connection
	database.InitDatabaseConnection()
	defer database.CloseDatabaseConnection()

	// Setup router
	r := mux.NewRouter()
	routes.SetupRoutes(r)

	// Start server
	port := ":5000"
	fmt.Printf("Server is running on port %s...\n", port)
	if err := http.ListenAndServe(port, r); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
