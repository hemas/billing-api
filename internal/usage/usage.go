package usage

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"billingapi/pkg/models"

	"github.com/jmoiron/sqlx"
)

// Usage struct with db tags for NamedExec
type Usage struct {
	UserID   int     `db:"user_id" json:"user_id"`
	Amount   float64 `db:"amount" json:"amount"`
	Resource string  `db:"resource" json:"resource"`
}

// AddUsageHandler handles POST /usage
func AddUsageHandler(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		var usage models.Usage
		err := json.NewDecoder(r.Body).Decode(&usage)
		if err != nil {
			http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
			return
		}

		if usage.Timestamp.IsZero() {
			usage.Timestamp = time.Now()
		}

		query := `
			INSERT INTO usage_logs (user_id, resource, amount, unit, timestamp)
			VALUES (:user_id, :resource, :amount, :unit, :timestamp)
			RETURNING id;
		`

		var newID int
		stmt, err := db.PrepareNamed(query)
		if err != nil {
			http.Error(w, "Failed to prepare query: "+err.Error(), http.StatusInternalServerError)
			return
		}

		err = stmt.Get(&newID, usage)
		if err != nil {
			http.Error(w, "Database insert failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "Usage added successfully with ID %d", newID)
	}
}

// GET /usage/{id}
func GetTotalUsageHandler(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		userIDStr := strings.TrimPrefix(r.URL.Path, "/usage/")
		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			http.Error(w, "Invalid User ID", http.StatusBadRequest)
			return
		}

		var total float64
		err = db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM usage_logs WHERE user_id=$1`, userID).Scan(&total)
		if err != nil {
			http.Error(w, "Database query failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		resp := models.UsageResponse{
			UserID:     userID,
			TotalUsage: total,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
