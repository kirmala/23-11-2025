package types

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/kirmala/23-11-2025/repository"
)

func ProcessError(w http.ResponseWriter, err error, resp any, successCode int) {
	if err != nil {
		log.Print(err)
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, repository.ErrNotFound.Error(), http.StatusNotFound)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	if resp != nil {
		w.Header().Set("Content-Type", "application/json")
	}

	w.WriteHeader(successCode)
	if resp != nil {
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("error encoding json: %v", err)
			return
		}
	}
}
