package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"price-track-backend/internal/db/dbtest"
)

// srv has no database; the unit tests below return before touching it.
var srv = &Server{}

func setupTestContext(userID string) context.Context {
	return context.WithValue(context.Background(), userIDKey, userID)
}

func TestNotificationsHandler_Unauthorized(t *testing.T) {
	req := httptest.NewRequest("GET", "/notifications", nil)
	w := httptest.NewRecorder()

	// Call without context (no userID)
	srv.notificationsHandler(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestNotificationsHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest("POST", "/notifications", nil)
	req = req.WithContext(setupTestContext("test-user-id"))
	w := httptest.NewRecorder()

	srv.notificationsHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestMarkNotificationReadHandler_Unauthorized(t *testing.T) {
	req := httptest.NewRequest("PATCH", "/notifications/123/read", nil)
	w := httptest.NewRecorder()

	// Call without context (no userID)
	srv.markNotificationReadHandler(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestMarkNotificationReadHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest("GET", "/notifications/123/read", nil)
	req = req.WithContext(setupTestContext("test-user-id"))
	w := httptest.NewRecorder()

	srv.markNotificationReadHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestNotificationsHandler_Integration(t *testing.T) {
	conn := dbtest.Open(t)
	s := New(conn)

	userID := "test-user-" + time.Now().Format("20060102150405.000000")
	_, err := conn.Exec(`
		INSERT INTO notifications (user_id, title, message, type)
		VALUES ($1, 'Test Notification', 'Test message', 'price_drop')
	`, userID)
	if err != nil {
		t.Fatalf("Failed to insert test notification: %v", err)
	}
	t.Cleanup(func() { conn.Exec("DELETE FROM notifications WHERE user_id = $1", userID) })

	req := httptest.NewRequest("GET", "/notifications", nil)
	req = req.WithContext(setupTestContext(userID))
	w := httptest.NewRecorder()

	s.notificationsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var notifications []Notification
	if err := json.NewDecoder(w.Body).Decode(&notifications); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	if len(notifications) != 1 {
		t.Fatalf("Expected 1 notification, got %d", len(notifications))
	}
	if notifications[0].Title != "Test Notification" {
		t.Errorf("Expected title 'Test Notification', got '%s'", notifications[0].Title)
	}
}
