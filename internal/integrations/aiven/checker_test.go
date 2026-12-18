package aiven

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sebx771/monitor-bot/internal/logger"
)

func newTestClient(token, baseURL string) *Client {
	return &Client{
		token:      token,
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func TestCheckDiscoversProjectsAndStartsPoweredOffServices(t *testing.T) {
	var puts atomic.Int32
	var authHeader string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/project":
			authHeader = r.Header.Get("Authorization")
			json.NewEncoder(w).Encode(ProjectsResponse{
				Projects: []Project{
					{Name: "proj-1"},
					{Name: "proj-2"},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/project/proj-1/service":
			json.NewEncoder(w).Encode(ServicesResponse{
				Services: []Service{
					{Name: "svc-on", Type: "pg", State: "RUNNING"},
					{Name: "svc-off", Type: "pg", State: "POWEROFF"},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/project/proj-2/service":
			json.NewEncoder(w).Encode(ServicesResponse{
				Services: []Service{
					{Name: "svc-redis", Type: "redis", State: "POWEROFF"},
				},
			})
		case r.Method == http.MethodPut:
			puts.Add(1)
			authHeader = r.Header.Get("Authorization")
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	checker := NewChecker(newTestClient("test-token", server.URL), logger.NewLogger("TEST"))

	results, err := checker.Check()
	if err != nil {
		t.Fatalf("Check returned unexpected error: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(results))
	}

	if puts.Load() != 2 {
		t.Fatalf("expected 2 PUTs, got %d", puts.Load())
	}

	if authHeader != "aivenv1 test-token" {
		t.Fatalf("incorrect auth header: %q", authHeader)
	}
}

func TestCheckDoesNotAbortOnServiceFailure(t *testing.T) {
	var puts atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/project":
			json.NewEncoder(w).Encode(ProjectsResponse{
				Projects: []Project{{Name: "proj-1"}},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/project/proj-1/service":
			json.NewEncoder(w).Encode(ServicesResponse{
				Services: []Service{
					{Name: "svc-1", Type: "pg", State: "POWEROFF"},
					{Name: "svc-2", Type: "pg", State: "POWEROFF"},
				},
			})
		case r.Method == http.MethodPut:
			puts.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	checker := NewChecker(newTestClient("test-token", server.URL), logger.NewLogger("TEST"))

	if _, err := checker.Check(); err != nil {
		t.Fatalf("Check returned unexpected error: %v", err)
	}

	if puts.Load() != 2 {
		t.Fatalf("expected 2 PUTs despite the failure, got %d", puts.Load())
	}
}

func TestCheckPartialProjectFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/project":
			json.NewEncoder(w).Encode(ProjectsResponse{
				Projects: []Project{
					{Name: "proj-ok"},
					{Name: "proj-fail"},
				},
			})
		case "/v1/project/proj-ok/service":
			json.NewEncoder(w).Encode(ServicesResponse{
				Services: []Service{{Name: "svc-1", Type: "pg", State: "RUNNING"}},
			})
		case "/v1/project/proj-fail/service":
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	checker := NewChecker(newTestClient("test-token", server.URL), logger.NewLogger("TEST"))

	results, err := checker.Check()
	if err == nil {
		t.Fatal("expected error when one project fails")
	}

	if !strings.Contains(err.Error(), "proj-fail") {
		t.Fatalf("expected error to mention proj-fail, got: %v", err)
	}

	if len(results) != 1 || results[0].Project != "proj-ok" {
		t.Fatalf("expected 1 successful project (proj-ok), got: %+v", results)
	}
}

func TestCheckListProjectsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	checker := NewChecker(newTestClient("bad-token", server.URL), logger.NewLogger("TEST"))

	_, err := checker.Check()
	if err == nil {
		t.Fatal("expected error when ListProjects fails")
	}

	if !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected error to mention status 401, got: %v", err)
	}
}
