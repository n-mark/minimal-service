package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]string{
		"status": "OK",
	}

	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/health/", healthHandler)

	log.Println("Server listening on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}