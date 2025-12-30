package httptest

import (
	"encoding/json"
	"fmt"
	"net/http"
	netHttpTest "net/http/httptest"
	"regexp"
	"testing"
)

// TestWebTest tests the WebTest utility with various test cases.
// It sets up a test HTTP server and runs multiple test scenarios.
// Each test case defines the HTTP method, path, payload, expected status code, and expected response body or pattern.
func TestWebTest(t *testing.T) {
	mux := http.NewServeMux()

	//nolint:errcheck
	tests := []struct {
		name       string
		handleFunc http.HandlerFunc
		testCase   TestCase
	}{
		{
			name: "ping",
			testCase: TestCase{
				Method:       "GET",
				Path:         "/ping",
				ExpectedCode: http.StatusOK,
				ExpectedBody: "pong",
			},
			handleFunc: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("pong"))
			},
		},
		{
			name: "not found",
			testCase: TestCase{
				Method:       "GET",
				Path:         "/notfound",
				ExpectedCode: http.StatusNotFound,
				ExpectedBody: "404 page not found",
			},
			handleFunc: func(w http.ResponseWriter, r *http.Request) {
				http.NotFound(w, r)
			},
		},
		{
			name: "post data",
			testCase: TestCase{
				Method:       "POST",
				Path:         "/",
				Payload:      map[string]any{"key": "value"},
				ExpectedCode: http.StatusOK,
				ExpectedBody: `{"key":"value"}`,
			},
			handleFunc: func(w http.ResponseWriter, r *http.Request) {
				var data map[string]any
				err := json.NewDecoder(r.Body).Decode(&data)
				if err != nil {
					http.Error(w, "Bad Request", http.StatusBadRequest)
					return
				}
				respBytes, _ := json.Marshal(data)
				w.Write(respBytes)
			},
		},
		{
			name: "bad request",
			testCase: TestCase{
				Method:       "POST",
				Path:         "/badrequest",
				Payload:      "invalid json",
				ExpectedCode: http.StatusBadRequest,
			},
			handleFunc: func(w http.ResponseWriter, r *http.Request) {
				var data map[string]any
				err := json.NewDecoder(r.Body).Decode(&data)
				if err != nil {
					http.Error(w, "Bad Request", http.StatusBadRequest)
					return
				}
				respBytes, _ := json.Marshal(data)
				w.Write(respBytes)
			},
		},
		{
			name: "internal server error",
			testCase: TestCase{
				Method:       "GET",
				Path:         "/internalerror",
				ExpectedCode: http.StatusInternalServerError,
				ExpectedBody: "Internal Server Error",
			},
			handleFunc: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			},
		},
		{
			name: "new ID",
			testCase: TestCase{
				Method:              "POST",
				Path:                "/test",
				Payload:             map[string]any{"name": "test"},
				ExpectedCode:        http.StatusCreated,
				ExpectedBodyPattern: `{"id":(?P<id>[0-9]+),"name":"(?P<name>[^"]+)"}`,
			},
			handleFunc: func(w http.ResponseWriter, r *http.Request) {
				var data map[string]any
				err := json.NewDecoder(r.Body).Decode(&data)
				if err != nil {
					http.Error(w, "Bad Request", http.StatusBadRequest)
					return
				}
				data["id"] = 1
				respBytes, _ := json.Marshal(data)
				w.WriteHeader(http.StatusCreated)
				w.Write(respBytes)
			},
		},
		{
			name: "get by ID",
			testCase: TestCase{
				Method:       "GET",
				Path:         "/test/:id",
				ExpectedCode: http.StatusOK,
				ExpectedBody: `{"id":1,"name":"test"}`,
			},
			handleFunc: func(w http.ResponseWriter, r *http.Request) {
				respBytes := []byte(`{"id":1,"name":"test"}`)
				w.Write(respBytes)
			},
		},
		{
			name: "put by ID",
			testCase: TestCase{
				Method:       "PUT",
				Path:         "/test",
				Payload:      `{"id"::id, "name":":name"}`,
				ExpectedCode: http.StatusOK,
				ExpectedBody: `{"id":1,"name":"test"}`,
			},
			handleFunc: func(w http.ResponseWriter, r *http.Request) {
				var data map[string]any
				err := json.NewDecoder(r.Body).Decode(&data)
				if err != nil {
					http.Error(w, "Bad Request", http.StatusBadRequest)
					return
				}

				respBytes, _ := json.Marshal(data)
				w.WriteHeader(http.StatusOK)
				w.Write(respBytes)
			},
		},
	}
	// Register handlers
	for _, tc := range tests {
		// Construct the full path with method
		path := fmt.Sprintf("%s %s", tc.testCase.Method, tc.testCase.Path)

		// Convert :param to {param} for path parameters
		var re = regexp.MustCompile(`(?m):(\w+)`)
		var substitution = "{$1}"
		path = re.ReplaceAllString(path, substitution)

		// Register the handler with the modified path
		mux.HandleFunc(path, tc.handleFunc)
	}

	// Create test server
	srv := netHttpTest.NewServer(mux)
	defer srv.Close()

	// Create WebTest instance
	wt := NewWebTest(srv.URL)

	// Run tests
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dur := wt.RunTest(t, tc.testCase)
			t.Logf("Test %q completed in %v", tc.name, dur)
		})
	}

}
