package main

import (
    "log"
    "net/http"
    "github.com/gorilla/mux"
    "your_project/internal/api"
    "your_project/internal/auth"
    "your_project/internal/db"
)

func main() {
    // Initialize the database connection
    err := db.Connect()
    if err != nil {
        log.Fatalf("Could not connect to the database: %v", err)
    }

    // Create a new router
    r := mux.NewRouter()

    // Set up authentication routes
    r.HandleFunc("/login", auth.LoginHandler).Methods("POST")

    // Set up HR API routes
    r.HandleFunc("/candidates", api.GetCandidatesHandler).Methods("GET")
    r.HandleFunc("/candidates", api.CreateCandidateHandler).Methods("POST")
    r.HandleFunc("/candidates/{id}", api.UpdateCandidateHandler).Methods("PUT")
    r.HandleFunc("/candidates/{id}", api.DeleteCandidateHandler).Methods("DELETE")

    // Start the server
    log.Println("Starting server on :8080")
    if err := http.ListenAndServe(":8080", r); err != nil {
        log.Fatalf("Could not start server: %v", err)
    }
}