package main

import (
	"log"
	"net/http"

	"billingapi/internal/billing"
	"billingapi/internal/db"
	"billingapi/internal/usage"
)

func main() {
	dbConn, err := db.ConnectDB()
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}
	defer dbConn.Close()

	log.Println("✅ Connected to database successfully")

	http.HandleFunc("/usage", usage.AddUsageHandler(dbConn))
	http.HandleFunc("/usage/", usage.GetTotalUsageHandler(dbConn))
	http.HandleFunc("/billing/", billing.BillingHandler(dbConn)) // <-- new billing endpoint

	log.Println("🚀 Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
