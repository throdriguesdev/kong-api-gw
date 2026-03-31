package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Event struct {
	ID               int       `json:"id"`
	Name             string    `json:"name"`
	Date             time.Time `json:"date"`
	TotalTickets     int       `json:"total_tickets"`
	AvailableTickets int       `json:"available_tickets"`
}

var events = []Event{
	{ID: 1, Name: "Go Conference 2024", Date: time.Now().AddDate(0, 1, 0), TotalTickets: 100, AvailableTickets: 100},
	{ID: 2, Name: "Kong Summit 2024", Date: time.Now().AddDate(0, 2, 0), TotalTickets: 200, AvailableTickets: 150},
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(events)
			return
		}
		if r.Method == http.MethodPost {
			// Mock creation
			var newEvent Event
			if err := json.NewDecoder(r.Body).Decode(&newEvent); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			newEvent.ID = len(events) + 1
			events = append(events, newEvent)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(newEvent)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	log.Printf("Event Service running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
