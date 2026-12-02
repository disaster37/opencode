package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sirupsen/logrus"

	"{{.ModulePath}}/internal/handler"
	"{{.ModulePath}}/internal/repository"
	"{{.ModulePath}}/internal/service"
)

// markerUI is a stub SPA fallback that writes a recognizable body.
type markerUI struct{}

func (markerUI) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, "<!doctype html>marker-ui")
}

func newServer() http.Handler {
	// Silence the request logger so tests stay quiet.
	logrus.SetOutput(io.Discard)

	repo := repository.NewMemoryGreetingRepository()
	svc := service.NewGreetingService(repo, "Hello")
	return handler.NewHTTP(svc).Handler(markerUI{})
}

func TestHTTPHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantCT     string
		assert     func(t *testing.T, body []byte, recorder *httptest.ResponseRecorder)
	}{
		{
			name:       "health",
			method:     http.MethodGet,
			path:       "/healthz",
			wantStatus: http.StatusOK,
			wantCT:     "application/json",
			assert: func(t *testing.T, body []byte, _ *httptest.ResponseRecorder) {
				var got map[string]string
				if err := json.Unmarshal(body, &got); err != nil {
					t.Fatalf("decode: %v", err)
				}
				if got["status"] != "ok" {
					t.Errorf("status = %q, want ok", got["status"])
				}
			},
		},
		{
			name:       "create greeting",
			method:     http.MethodPost,
			path:       "/api/v1/greetings",
			body:       `{"name":"Ada"}`,
			wantStatus: http.StatusCreated,
			wantCT:     "application/json",
			assert: func(t *testing.T, body []byte, _ *httptest.ResponseRecorder) {
				var got struct {
					Message   string `json:"message"`
					CreatedAt string `json:"created_at"`
				}
				if err := json.Unmarshal(body, &got); err != nil {
					t.Fatalf("decode: %v", err)
				}
				if got.Message != "Hello, Ada!" {
					t.Errorf("message = %q, want %q", got.Message, "Hello, Ada!")
				}
				if got.CreatedAt == "" {
					t.Error("created_at is empty, want a timestamp")
				}
			},
		},
		{
			name:       "empty name is 400",
			method:     http.MethodPost,
			path:       "/api/v1/greetings",
			body:       `{"name":"   "}`,
			wantStatus: http.StatusBadRequest,
			wantCT:     "application/json",
		},
		{
			name:       "list greetings",
			method:     http.MethodGet,
			path:       "/api/v1/greetings",
			wantStatus: http.StatusOK,
			wantCT:     "application/json",
			assert: func(t *testing.T, body []byte, _ *httptest.ResponseRecorder) {
				var got struct {
					Greetings []struct {
						Message string `json:"message"`
					} `json:"greetings"`
				}
				if err := json.Unmarshal(body, &got); err != nil {
					t.Fatalf("decode: %v", err)
				}
				if got.Greetings == nil {
					t.Error("greetings is nil, want an empty array")
				}
			},
		},
		{
			name:       "unknown api path is JSON 404",
			method:     http.MethodGet,
			path:       "/api/v1/missing",
			wantStatus: http.StatusNotFound,
			wantCT:     "application/json",
			assert: func(t *testing.T, body []byte, _ *httptest.ResponseRecorder) {
				var got struct {
					Error string `json:"error"`
					Path  string `json:"path"`
				}
				if err := json.Unmarshal(body, &got); err != nil {
					t.Fatalf("decode: %v", err)
				}
				if got.Error != "not found" {
					t.Errorf("error = %q, want not found", got.Error)
				}
				if got.Path != "/api/v1/missing" {
					t.Errorf("path = %q, want /api/v1/missing", got.Path)
				}
			},
		},
		{
			name:       "unknown api method is JSON 404",
			method:     http.MethodDelete,
			path:       "/api/v1/greetings",
			wantStatus: http.StatusNotFound,
			wantCT:     "application/json",
		},
		{
			name:       "spa fallback delegates to ui",
			method:     http.MethodGet,
			path:       "/dashboard",
			wantStatus: http.StatusOK,
			wantCT:     "text/html; charset=utf-8",
			assert: func(t *testing.T, body []byte, _ *httptest.ResponseRecorder) {
				if !bytes.Contains(body, []byte("marker-ui")) {
					t.Errorf("body = %q, want the stub ui marker", body)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var reader io.Reader
			if tt.body != "" {
				reader = bytes.NewBufferString(tt.body)
			}
			req := httptest.NewRequestWithContext(context.Background(), tt.method, tt.path, reader)
			rec := httptest.NewRecorder()

			newServer().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.wantCT {
				t.Errorf("Content-Type = %q, want %q", got, tt.wantCT)
			}
			if tt.assert != nil {
				tt.assert(t, rec.Body.Bytes(), rec)
			}
		})
	}
}

func TestHTTPHandlerListAfterCreate(t *testing.T) {
	t.Parallel()

	server := newServer()

	createReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/greetings", bytes.NewBufferString(`{"name":"Ada"}`))
	server.ServeHTTP(httptest.NewRecorder(), createReq)

	listReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/greetings", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, listReq)

	var got struct {
		Greetings []struct {
			Message string `json:"message"`
		} `json:"greetings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Greetings) != 1 {
		t.Fatalf("greetings = %d, want 1", len(got.Greetings))
	}
	if got.Greetings[0].Message != "Hello, Ada!" {
		t.Errorf("message = %q, want %q", got.Greetings[0].Message, "Hello, Ada!")
	}
}
