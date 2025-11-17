package billing

import (
	"billingapi/pkg/models"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/jmoiron/sqlx"
)

// CalculateBilling returns total cost and breakdown per resource type
func CalculateBilling(userID int, db *sqlx.DB) (float64, map[string]float64, error) {
	breakdown := make(map[string]float64)
	var total float64

	rows, err := db.Queryx(`SELECT resource, SUM(amount) as total_amount FROM usage_logs WHERE user_id=$1 GROUP BY resource`, userID)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var resource string
		var amount float64
		if err := rows.Scan(&resource, &amount); err != nil {
			return 0, nil, err
		}

		// Simple billing logic: assume $1 per unit
		breakdown[resource] = amount
		total += amount
	}

	return total, breakdown, nil
}

// Handler for GET /billing/{id}
func BillingHandler(db *sqlx.DB) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(405)
			w.Write([]byte("Method Not Allowed"))
			return
		}

		userIDStr := r.URL.Path[len("/billing/"):]
		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			w.WriteHeader(400)
			w.Write([]byte("Invalid User ID"))
			return
		}

		total, breakdown, err := CalculateBilling(userID, db)
		if err != nil {
			w.WriteHeader(500)
			w.Write([]byte("Error calculating billing: " + err.Error()))
			return
		}

		resp := models.BillingResponse{
			UserID:    userID,
			TotalCost: total,
			Breakdown: breakdown,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
