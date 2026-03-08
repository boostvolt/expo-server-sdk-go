package expo

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSendPushNotifications_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != sendPath {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("content-type = %s", ct)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"status": "ok", "id": "receipt-1"},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	tickets, err := client.SendPushNotifications(context.Background(), []PushMessage{
		{To: []string{"ExpoPushToken[abc]"}, Body: "hello"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(tickets) != 1 {
		t.Fatalf("got %d tickets, want 1", len(tickets))
	}
	if !tickets[0].Ok() || tickets[0].ID != "receipt-1" {
		t.Errorf("unexpected ticket: %+v", tickets[0])
	}
}

func TestSendPushNotifications_MultipleRecipients(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"status": "ok", "id": "r1"},
				{"status": "ok", "id": "r2"},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	tickets, err := client.SendPushNotifications(context.Background(), []PushMessage{
		{To: []string{"token1", "token2"}, Body: "hello"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(tickets) != 2 {
		t.Fatalf("got %d tickets, want 2", len(tickets))
	}
}

func TestSendPushNotifications_TicketCountMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"status": "ok", "id": "r1"},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	_, err := client.SendPushNotifications(context.Background(), []PushMessage{
		{To: []string{"token1", "token2"}, Body: "hello"},
	})
	if err == nil {
		t.Fatal("expected error for ticket count mismatch")
	}
	if !strings.Contains(err.Error(), "expected 2 tickets but got 1") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSendPushNotifications_ErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]any{
				{"code": "VALIDATION_ERROR", "message": "invalid token"},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	_, err := client.SendPushNotifications(context.Background(), []PushMessage{
		{To: []string{"bad-token"}, Body: "hello"},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 400 {
		t.Errorf("status = %d, want 400", apiErr.StatusCode)
	}
	if len(apiErr.Errors) != 1 || apiErr.Errors[0].Code != "VALIDATION_ERROR" {
		t.Errorf("unexpected errors: %+v", apiErr.Errors)
	}
}

func TestSendPushNotifications_Gzip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Encoding") != "gzip" {
			t.Error("expected gzip content-encoding")
		}
		gz, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Fatalf("failed to create gzip reader: %v", err)
		}
		defer gz.Close()
		body, err := io.ReadAll(gz)
		if err != nil {
			t.Fatalf("failed to read gzipped body: %v", err)
		}
		var msgs []json.RawMessage
		if err := json.Unmarshal(body, &msgs); err != nil {
			t.Fatalf("failed to unmarshal: %v", err)
		}

		// Return one ticket per message.
		tickets := make([]map[string]any, len(msgs))
		for i := range msgs {
			tickets[i] = map[string]any{"status": "ok", "id": "r"}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"data": tickets}); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	// Create enough messages to exceed gzip threshold.
	messages := make([]PushMessage, 20)
	for i := range messages {
		messages[i] = PushMessage{
			To:   []string{"ExpoPushToken[abc]"},
			Body: strings.Repeat("x", 100),
		}
	}

	client := NewClient(WithBaseURL(srv.URL))
	_, err := client.SendPushNotifications(context.Background(), messages)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSendPushNotifications_Retry429(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts <= 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			if _, err := w.Write([]byte(`{"errors":[{"message":"rate limited"}]}`)); err != nil {
				t.Fatal(err)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"status": "ok", "id": "r1"}},
		}); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRetryMinTimeout(1*time.Millisecond))
	tickets, err := client.SendPushNotifications(context.Background(), []PushMessage{
		{To: []string{"token"}, Body: "hello"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
	if len(tickets) != 1 {
		t.Errorf("got %d tickets", len(tickets))
	}
}

func TestSendPushNotifications_Retry429_Exhausted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		if _, err := w.Write([]byte(`{"errors":[{"message":"rate limited"}]}`)); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRetryMinTimeout(1*time.Millisecond))
	_, err := client.SendPushNotifications(context.Background(), []PushMessage{
		{To: []string{"token"}, Body: "hello"},
	})
	if err == nil {
		t.Fatal("expected error after retries exhausted")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.StatusCode != 429 {
		t.Errorf("status = %d, want 429", apiErr.StatusCode)
	}
}

func TestSendPushNotifications_ContextCanceled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		if _, err := w.Write([]byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := NewClient(WithBaseURL(srv.URL), WithRetryMinTimeout(1*time.Millisecond))
	_, err := client.SendPushNotifications(ctx, []PushMessage{
		{To: []string{"token"}, Body: "hello"},
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSendPushNotifications_AccessToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-token" {
			t.Errorf("authorization = %q, want %q", auth, "Bearer test-token")
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"status": "ok", "id": "r1"}},
		}); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithAccessToken("test-token"))
	_, err := client.SendPushNotifications(context.Background(), []PushMessage{
		{To: []string{"token"}, Body: "hello"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetPushNotificationReceipts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != receiptsPath {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var req struct {
			IDs []string `json:"ids"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			t.Fatal(err)
		}
		if len(req.IDs) != 2 {
			t.Errorf("expected 2 IDs, got %d", len(req.IDs))
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"r1": map[string]any{"status": "ok"},
				"r2": map[string]any{"status": "error", "message": "device not registered", "details": map[string]any{"error": "DeviceNotRegistered"}},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	receipts, err := client.GetPushNotificationReceipts(context.Background(), []string{"r1", "r2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(receipts) != 2 {
		t.Fatalf("got %d receipts, want 2", len(receipts))
	}
	if !receipts["r1"].Ok() {
		t.Error("r1 should be ok")
	}
	if receipts["r2"].Ok() {
		t.Error("r2 should not be ok")
	}
	if receipts["r2"].Details == nil || receipts["r2"].Details.Error != PushErrorDeviceNotRegistered {
		t.Errorf("unexpected r2 details: %+v", receipts["r2"].Details)
	}
}
