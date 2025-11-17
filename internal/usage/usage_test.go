package usage_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"billingapi/internal/usage"
	"billingapi/pkg/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func TestGetTotalUsageHandler(t *testing.T) {

	// --- Create mock database ---
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error creating mock DB: %v", err)
	}
	sqlxDB := sqlx.NewDb(db, "sqlmock")

	// --- Fake database reply ---
	rows := sqlmock.NewRows([]string{"sum"}).AddRow(25.5)
	mock.ExpectQuery(`SELECT COALESCE\(SUM\(amount\),0\) FROM usage_logs WHERE user_id=\$1`).
		WithArgs(123).
		WillReturnRows(rows)

	handler := usage.GetTotalUsageHandler(sqlxDB)

	// --- Create fake HTTP request ---
	req := httptest.NewRequest("GET", "/usage/123", nil)
	w := httptest.NewRecorder()

	// --- Call the handler ---
	handler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", w.Code)
	}

	var resp models.UsageResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.UserID != 123 {
		t.Errorf("Expected user_id=123, got %d", resp.UserID)
	}

	if resp.TotalUsage != 25.5 {
		t.Errorf("Expected total=25.5, got %v", resp.TotalUsage)
	}
}
