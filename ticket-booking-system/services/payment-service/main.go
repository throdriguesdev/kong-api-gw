package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type PaymentRequest struct {
	BookingID int     `json:"booking_id"`
	Amount    float64 `json:"amount"`
}

type PaymentResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/payments", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			var req PaymentRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			// Mock Payment Logic
			resp := PaymentResponse{
				TransactionID: "tx_123456789",
				Status:        "SUCCESS",
			}
			
			log.Printf("Processed payment for booking %d: $%.2f", req.BookingID, req.Amount)

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(resp)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	log.Printf("Payment Service running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
