package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		log.Println(err)
	}

}

func writeError(w http.ResponseWriter, status int, message string) {
	response := ErrorResponse{
		Error: message,
	}
	writeJSON(w, status, response)

}
