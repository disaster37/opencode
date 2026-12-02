// Package handler adapts the application to inbound interfaces. This file is
// the HTTP adapter; the CLI adapter lives alongside it in the base template.
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"

	"{{.ModulePath}}/internal/domain"
	"{{.ModulePath}}/internal/service"
)

// HTTP is the net/http adapter for the greeting use case.
type HTTP struct {
	greetings *service.GreetingService
}

// NewHTTP wires the adapter to the application service.
func NewHTTP(greetings *service.GreetingService) *HTTP {
	return &HTTP{greetings: greetings}
}

// maxRequestBodyBytes caps the JSON request body so a client cannot exhaust
// memory with an unbounded POST.
const maxRequestBodyBytes = 1 << 20 // 1 MiB

// createGreetingRequest is the POST /api/v1/greetings body.
type createGreetingRequest struct {
	Name string `json:"name"`
}

// greetingResponse is the wire representation of a domain.Greeting.
type greetingResponse struct {
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// listGreetingsResponse is the GET /api/v1/greetings body.
type listGreetingsResponse struct {
	Greetings []greetingResponse `json:"greetings"`
}

// errorResponse is the JSON body for every API error.
type errorResponse struct {
	Error string `json:"error"`
	Path  string `json:"path,omitempty"`
}

// Handler returns the routed HTTP handler. The supplied ui handler serves every
// path that is not an API route, so the caller decides how the SPA fallback is
// wired without this package importing internal/web.
func (h *HTTP) Handler(ui http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /api/v1/greetings", h.listGreetings)
	mux.HandleFunc("POST /api/v1/greetings", h.createGreeting)
	// Any other /api/* path or method gets a JSON 404 rather than the SPA.
	mux.HandleFunc("/api/", h.apiNotFound)
	mux.Handle("/", ui)
	return requestLogger(logrus.StandardLogger(), mux)
}

func (h *HTTP) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *HTTP) listGreetings(w http.ResponseWriter, r *http.Request) {
	greetings, err := h.greetings.List(r.Context())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	out := listGreetingsResponse{Greetings: make([]greetingResponse, 0, len(greetings))}
	for _, g := range greetings {
		out.Greetings = append(out.Greetings, toResponse(g))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *HTTP) createGreeting(w http.ResponseWriter, r *http.Request) {
	var req createGreetingRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	greeting, err := h.greetings.Greet(r.Context(), req.Name)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toResponse(greeting))
}

func (h *HTTP) apiNotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, errorResponse{Error: "not found", Path: r.URL.Path})
}

// writeServiceError maps a service error to a status code, logging the real
// error so internals never reach the client.
func (h *HTTP) writeServiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrEmptyName) {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "name must not be empty"})
		return
	}
	logrus.WithError(err).Error("request failed")
	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
}

func toResponse(g domain.Greeting) greetingResponse {
	return greetingResponse{Message: g.Message, CreatedAt: g.CreatedAt}
}

// writeJSON writes v as JSON with the given status. The status and headers are
// already committed by the time the body is encoded, so an encode error can
// only be logged, not surfaced to the client.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logrus.WithError(err).Error("failed to encode response body")
	}
}

// statusRecorder captures the response status for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// requestLogger logs method, path, status, and duration for every request.
func requestLogger(logger *logrus.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.WithFields(logrus.Fields{
			"method":   r.Method,
			"path":     r.URL.Path,
			"status":   rec.status,
			"duration": time.Since(start).String(),
		}).Info("request")
	})
}
