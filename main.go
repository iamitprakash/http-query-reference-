package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// Item represents a resource in our mock database.
type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

// SearchQuery represents the structured parameters of a search request.
type SearchQuery struct {
	Query string `json:"q"`
	Limit int    `json:"limit"`
}

// Mock database to query against.
var database = []Item{
	{ID: 1, Name: "Go", Category: "Languages", Description: "Go is an open source programming language designed for building simple, rapid, and reliable software."},
	{ID: 2, Name: "Rust", Category: "Languages", Description: "Rust is a multi-paradigm, general-purpose programming language designed for performance and safety."},
	{ID: 3, Name: "Python", Category: "Languages", Description: "Python is a high-level, general-purpose programming language."},
	{ID: 4, Name: "TypeScript", Category: "Languages", Description: "TypeScript is a strongly typed programming language that builds on JavaScript."},
	{ID: 5, Name: "Go Web Development", Category: "Books", Description: "A comprehensive guide to web development in Go."},
}

func main() {
	mode := flag.String("mode", "demo", "Mode to run: 'demo', 'server', or 'client'")
	addr := flag.String("addr", "127.0.0.1:8080", "Server address to listen on or connect to")
	flag.Parse()

	switch *mode {
	case "server":
		runServer(*addr)
	case "client":
		runClient(*addr)
	case "demo":
		runDemo()
	default:
		fmt.Printf("Unknown mode: %s. Use 'demo', 'server', or 'client'\n", *mode)
		os.Exit(1)
	}
}

// runServer starts the HTTP server listening on the specified address.
func runServer(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/search", searchHandler)

	fmt.Printf("[SERVER] Starting server on http://%s...\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("[SERVER] Failed to start server: %v", err)
	}
}

// searchHandler handles search requests. It supports:
// - GET: Uses URL query parameters (traditional way).
// - QUERY: Uses a JSON request body (RFC 10008 way).
func searchHandler(w http.ResponseWriter, r *http.Request) {
	var sq SearchQuery

	switch r.Method {
	case "GET":
		// Traditional GET retrieval using URL parameters
		sq.Query = r.URL.Query().Get("q")
		limitStr := r.URL.Query().Get("limit")
		sq.Limit = 10 // Default limit
		if limitStr != "" {
			var limit int
			if _, err := fmt.Sscanf(limitStr, "%d", &limit); err == nil && limit > 0 {
				sq.Limit = limit
			}
		}
		fmt.Printf("[SERVER] Received GET request. Query: %q, Limit: %d\n", sq.Query, sq.Limit)

	case "QUERY":
		// HTTP QUERY method request body parsing
		// Standardized in RFC 10008
		contentType := r.Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, "application/json") {
			http.Error(w, "Content-Type must be application/json for QUERY requests", http.StatusUnsupportedMediaType)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		if err := json.Unmarshal(body, &sq); err != nil {
			http.Error(w, "Invalid JSON in request body", http.StatusBadRequest)
			return
		}
		fmt.Printf("[SERVER] Received HTTP QUERY request! Request Body: %s\n", string(body))

	default:
		// Reject other methods. Since QUERY is safe and idempotent,
		// clients should not use unsafe methods like POST/PUT for searches unless mutating state.
		w.Header().Set("Allow", "GET, QUERY")
		http.Error(w, "Method not allowed. Use GET or QUERY.", http.StatusMethodNotAllowed)
		return
	}

	// Execute search logic
	results := performSearch(sq)

	// Send JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(results); err != nil {
		log.Printf("[SERVER] Failed to encode response: %v", err)
	}
}

// performSearch filters mock database items based on the SearchQuery.
func performSearch(sq SearchQuery) []Item {
	var results []Item
	queryLower := strings.ToLower(sq.Query)

	for _, item := range database {
		if sq.Query == "" ||
			strings.Contains(strings.ToLower(item.Name), queryLower) ||
			strings.Contains(strings.ToLower(item.Description), queryLower) ||
			strings.Contains(strings.ToLower(item.Category), queryLower) {
			results = append(results, item)
			if sq.Limit > 0 && len(results) >= sq.Limit {
				break
			}
		}
	}
	return results
}

// runClient creates and executes a QUERY request against the server.
func runClient(addr string) {
	client := &http.Client{Timeout: 5 * time.Second}

	// 1. Prepare search query JSON payload
	searchReq := SearchQuery{
		Query: "Go",
		Limit: 2,
	}
	reqBody, err := json.Marshal(searchReq)
	if err != nil {
		log.Fatalf("[CLIENT] Failed to marshal query: %v", err)
	}

	url := fmt.Sprintf("http://%s/search", addr)
	fmt.Printf("[CLIENT] Preparing HTTP QUERY request with body: %s\n", string(reqBody))
	fmt.Printf("[CLIENT] Sending HTTP QUERY to %s...\n", url)

	// 2. Build the HTTP request specifying "QUERY" as the method
	req, err := http.NewRequest("QUERY", url, bytes.NewBuffer(reqBody))
	if err != nil {
		log.Fatalf("[CLIENT] Failed to build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 3. Perform request
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("[CLIENT] Request failed: %v", err)
	}
	defer resp.Body.Close()

	// 4. Log the result
	fmt.Printf("[CLIENT] Received Response Status: %s\n", resp.Status)
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("[CLIENT] Failed to read response body: %v", err)
	}

	var results []Item
	if err := json.Unmarshal(respBody, &results); err != nil {
		fmt.Printf("[CLIENT] Response is not valid JSON. Raw: %s\n", string(respBody))
		return
	}

	fmt.Println("[CLIENT] Results received:")
	for _, item := range results {
		fmt.Printf(" - ID: %d | Name: %q | Description: %q\n", item.ID, item.Name, item.Description)
	}
}

// runDemo fires up the server on an ephemeral port in a background goroutine,
// executes a query request from the client, and shuts down cleanly.
func runDemo() {
	fmt.Println("[DEMO] Starting demonstration...")

	// Listen on port 0 to get an ephemeral (free) port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("[DEMO] Failed to allocate port: %v", err)
	}
	addr := listener.Addr().String()

	mux := http.NewServeMux()
	mux.HandleFunc("/search", searchHandler)

	srv := &http.Server{
		Handler: mux,
	}

	// Start server in background
	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[SERVER] Server crashed: %v", err)
		}
	}()
	fmt.Printf("[SERVER] Background server started on http://%s\n", addr)

	// Wait briefly for server to spin up
	time.Sleep(100 * time.Millisecond)

	// Run the client query against our local server address
	runClient(addr)

	// Shut down server cleanly
	fmt.Println("[DEMO] Shutting down background server...")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[DEMO] Server shutdown error: %v", err)
	}
	fmt.Println("[DEMO] Demonstration completed successfully.")
}
