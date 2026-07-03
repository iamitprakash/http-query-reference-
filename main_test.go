package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchHandler_GET(t *testing.T) {
	req, err := http.NewRequest("GET", "/search?q=Rust&limit=1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(searchHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var results []Item
	if err := json.Unmarshal(rr.Body.Bytes(), &results); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}

	if results[0].Name != "Rust" {
		t.Errorf("expected result to be 'Rust', got %q", results[0].Name)
	}
}

func TestSearchHandler_QUERY(t *testing.T) {
	queryBody := []byte(`{"q": "Go", "limit": 2}`)
	req, err := http.NewRequest("QUERY", "/search", bytes.NewBuffer(queryBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(searchHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var results []Item
	if err := json.Unmarshal(rr.Body.Bytes(), &results); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}

	for _, item := range results {
		if item.Name != "Go" && item.Name != "Go Web Development" {
			t.Errorf("unexpected item name: %s", item.Name)
		}
	}
}

func TestSearchHandler_QUERY_InvalidContentType(t *testing.T) {
	queryBody := []byte(`{"q": "Go", "limit": 2}`)
	req, err := http.NewRequest("QUERY", "/search", bytes.NewBuffer(queryBody))
	if err != nil {
		t.Fatal(err)
	}
	// Missing Content-Type or wrong Content-Type
	req.Header.Set("Content-Type", "text/plain")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(searchHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusUnsupportedMediaType {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnsupportedMediaType)
	}
}

func TestSearchHandler_MethodNotAllowed(t *testing.T) {
	req, err := http.NewRequest("POST", "/search", bytes.NewBuffer([]byte(`{}`)))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(searchHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusMethodNotAllowed)
	}

	allowHeader := rr.Header().Get("Allow")
	if allowHeader != "GET, QUERY" {
		t.Errorf("expected Allow header to be 'GET, QUERY', got %q", allowHeader)
	}
}
