package main

import (
	"backend/handlers"
	"backend/middleware"
	"context"
	"fmt"
	"os"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

func main() {
	conn, err := pgx.Connect(context.Background(), "DB_URL")
	if err != nil {
		fmt.Println("Failed connect database")
		os.Exit()
	}
	defer conn.Close(context.Background())

	r := mux.NewRouter()
	r.HandleFunc("/login", handlers.Login).Methods("POST")

	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.AuthMiddleware)
}
