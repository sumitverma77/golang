package main

import (
    "encoding/json"
    "fmt"
    "net/http"
)

// Response struct for JSON response
type Response struct {
    Message string `json:"message"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
    // Set content type to JSON
    w.Header().Set("Content-Type", "application/json")

    response := Response{Message: "Hello, World from Go API!"}

    // Encode struct to JSON and send response
    json.NewEncoder(w).Encode(response)
}

func main() {
    http.HandleFunc("/hello", helloHandler) // endpoint: /hello

    fmt.Println("Server started at http://localhost:8080")
    http.ListenAndServe(":8080", nil) // start server on port 8080
}
