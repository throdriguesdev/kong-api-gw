package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type NotificationRequest struct {
	UserID  int    `json:"user_id"`
	Message string `json:"message"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/notify", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			var req NotificationRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			// Mock Notification
			log.Printf("Sending notification to User %d: %s", req.UserID, req.Message)

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"status": "sent"})
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	log.Printf("Notification Service running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
