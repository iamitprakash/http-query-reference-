# Go HTTP QUERY Method Reference (RFC 10008)

This repository contains reference code demonstrating how to use the HTTP `QUERY` method (RFC 10008, published in June 2026) in both a Go server and client.

The `QUERY` method is designed to perform safe, idempotent read operations that require complex, structured, or sensitive parameters which are too large or insecure for a standard `GET` query string, but do not belong in a state-changing `POST` request.

---

## Why HTTP `QUERY`?

Historically, web developers had to choose between two imperfect options for complex read-only queries (e.g., searches, database queries, GraphQL, reports):

1. **`GET`:** The semantically correct method for safe/idempotent reads. However, it does not support a request body, forcing developers to pack complex parameters into URL query parameters. This is subject to browser/proxy length limits (usually ~2KB) and leaks sensitive parameters (like user IDs or keys) into server logs, browser history, and referer headers.
2. **`POST`:** Supports a request body for complex parameters. However, `POST` is semantically **unsafe and non-idempotent** (indicating a state change). This prevents responses from being cached by default, hinders proxy-level optimizations, and causes browsers to prompt users with "Are you sure you want to resubmit this form?" on page reloads.

**`QUERY` solves this by offering the best of both worlds:**
- **Safe and Idempotent:** Semantically represents a read-only request. Safe to retry, cache, and pre-fetch.
- **Supports Request Body:** Allows sending JSON, XML, or custom structured payloads in the request body.

### Method Comparison

| Method | Safe | Idempotent | Request Body | Cacheable | Primary Purpose |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **`GET`** | **Yes** | **Yes** | No | **Yes** | Fetching a resource using simple URL params |
| **`POST`** | No | No | **Yes** | No | Creating resources or executing state-altering actions |
| **`QUERY`** | **Yes** | **Yes** | **Yes** | **Yes** | Complex, read-only queries (e.g., search, reports) |

---

## Code Overview

- [go.mod](go.mod): Go module definition.
- [main.go](main.go): Single-file implementation containing:
  - **Server:** An HTTP server with a handler `/search` that handles both traditional `GET` (url parameters) and `QUERY` (JSON request body) requests.
  - **Client:** An HTTP client that constructs an `http.Request` with the `"QUERY"` method, sets the payload, and parses the response.
  - **Demo Mode:** Spawns the server on a random port in a background goroutine, issues a `QUERY` request from the client, prints the logs of the entire flow, and shuts down cleanly.
- [main_test.go](main_test.go): Comprehensive unit tests verifying handler behavior for GET, QUERY, missing headers, and unsupported verbs.

---

## How to Run

### Prerequisite
Make sure you have [Go](https://go.dev/doc/install) installed (Go 1.22+ is recommended).

### 1. Run the Combined Demo
The default mode runs both the server and client concurrently in a single process to show the full lifecycle:
```bash
go run main.go
```

**Expected output:**
```text
[DEMO] Starting demonstration...
[SERVER] Background server started on http://127.0.0.1:51234
[CLIENT] Preparing HTTP QUERY request with body: {"q":"Go","limit":2}
[CLIENT] Sending HTTP QUERY to http://127.0.0.1:51234/search...
[SERVER] Received HTTP QUERY request! Request Body: {"q":"Go","limit":2}
[CLIENT] Received Response Status: 200 OK
[CLIENT] Results received:
 - ID: 1 | Name: "Go" | Description: "Go is an open source programming language..."
 - ID: 5 | Name: "Go Web Development" | Description: "A comprehensive guide to web development..."
[DEMO] Shutting down background server...
[DEMO] Demonstration completed successfully.
```

### 2. Run the Server Separately
To start a persistent server:
```bash
go run main.go -mode=server -addr=127.0.0.1:8080
```

### 3. Run the Client Separately
In another terminal, run the client to query the server:
```bash
go run main.go -mode=client -addr=127.0.0.1:8080
```

### 4. Query using cURL
You can query the running server using standard tools like `curl`. Just use `-X QUERY` to set the custom verb:
```bash
curl -X QUERY http://127.0.0.1:8080/search \
  -H "Content-Type: application/json" \
  -d '{"q": "Rust", "limit": 1}'
```

---

## Running the Tests

To verify that the implementation adheres to HTTP QUERY standards (including responding with `405 Method Not Allowed` for invalid methods and reporting valid options in the `Allow` header):
```bash
go test -v ./...
```
