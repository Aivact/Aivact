// Package httpapi exposes a single-tenant, verify-only authenticated service.
package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Aivact/Aivact/internal/storage"
	"github.com/Aivact/Aivact/pkg/aivact"
	"github.com/Aivact/Aivact/schemas"
)

type Verifier interface {
	Ready() bool
	Verify(context.Context, string, *bool) (aivact.Report, error)
}
type Handler struct {
	verifier   Verifier
	token      [32]byte
	slots      chan struct{}
	mu         sync.Mutex
	counts     map[string]uint64
	duration   float64
	rejections map[string]uint64
	log        io.Writer
}

func ValidToken(token string) bool {
	if len(token) < 32 || len(token) > 512 {
		return false
	}
	for _, c := range []byte(token) {
		if c < 33 || c > 126 {
			return false
		}
	}
	return true
}
func TokenFromEnv() (string, error) {
	file, value := os.Getenv("AIVACT_API_TOKEN_FILE"), os.Getenv("AIVACT_API_TOKEN")
	if (file == "") == (value == "") {
		return "", errors.New("Configure exactly one service token source")
	}
	if file != "" {
		// Projected secrets may be symlinks; the resolved target must be regular.
		resolved, e := filepath.EvalSymlinks(file)
		if e != nil {
			return "", errors.New("Service token file is unavailable")
		}
		b, e := storage.Read(filepath.Dir(resolved), filepath.Base(resolved), 1024)
		if e != nil || len(b) > 1024 {
			return "", errors.New("Service token file exceeds limit or is unreadable")
		}
		value = strings.TrimSpace(string(b))
	}
	if !ValidToken(value) {
		return "", errors.New("Service token must be 32–512 printable nonspace ASCII characters")
	}
	return value, nil
}
func New(v Verifier, token string, concurrency int, log io.Writer) (*Handler, error) {
	if !ValidToken(token) || concurrency < 1 || concurrency > 8 {
		return nil, errors.New("Invalid service token or concurrency")
	}
	if log == nil {
		log = io.Discard
	}
	return &Handler{verifier: v, token: sha256.Sum256([]byte(token)), slots: make(chan struct{}, concurrency), counts: map[string]uint64{"passed": 0, "failed": 0, "unknown": 0}, log: log, rejections: map[string]uint64{}}, nil
}

// reject records only fixed reason codes, never request paths or credentials.
func (h *Handler) reject(w http.ResponseWriter, code int, reason string) {
	h.mu.Lock()
	h.rejections[reason]++
	h.mu.Unlock()
	jsonResponse(w, code, map[string]any{"error": reason})
}

func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := storage.ID()
	w.Header().Set("X-Request-ID", id)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodPost && (r.ContentLength != 0 || len(r.TransferEncoding) != 0) {
		h.reject(w, 413, "request_body_not_allowed")
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/health/live" {
		jsonResponse(w, 200, map[string]any{"status": "ok"})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/health/ready" {
		if h.verifier.Ready() {
			jsonResponse(w, 200, map[string]any{"status": "ready"})
		} else {
			jsonResponse(w, 503, map[string]any{"status": "unavailable"})
		}
		return
	}
	verify := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/v1/tasks/") && strings.HasSuffix(r.URL.Path, "/verify")
	metrics := r.Method == http.MethodGet && r.URL.Path == "/metrics"
	openapi := r.Method == http.MethodGet && r.URL.Path == "/v1/openapi.json"
	if !verify && !metrics && !openapi {
		h.reject(w, 404, "not_found")
		return
	}
	auth := r.Header.Values("Authorization")
	parts := strings.SplitN(r.Header.Get("Authorization"), " ", 2)
	candidate := ""
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		candidate = parts[1]
	}
	sum := sha256.Sum256([]byte(candidate))
	if len(auth) != 1 || subtle.ConstantTimeCompare(h.token[:], sum[:]) != 1 {
		w.Header().Set("WWW-Authenticate", "Bearer")
		h.reject(w, 401, "unauthorized")
		return
	}
	if openapi {
		jsonResponse(w, 200, OpenAPI())
		return
	}
	if metrics {
		h.mu.Lock()
		defer h.mu.Unlock()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintln(w, "# TYPE aivact_verifications_total counter")
		for _, s := range []string{"passed", "failed", "unknown"} {
			fmt.Fprintf(w, "aivact_verifications_total{status=%q} %d\n", s, h.counts[s])
		}
		fmt.Fprintln(w, "# TYPE aivact_requests_rejected_total counter")
		for _, reason := range []string{"request_body_not_allowed", "not_found", "unauthorized", "invalid_request", "verifier_busy", "verification_unavailable"} {
			fmt.Fprintf(w, "aivact_requests_rejected_total{reason=%q} %d\n", reason, h.rejections[reason])
		}
		fmt.Fprintf(w, "# TYPE aivact_verification_duration_seconds_sum counter\naivact_verification_duration_seconds_sum %g\n", h.duration)
		return
	}
	task := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1/tasks/"), "/verify")
	if !aivact.ValidTaskID(task) {
		h.reject(w, 422, "invalid_request")
		return
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		w.Header().Set("Retry-After", "1")
		h.reject(w, 503, "verifier_busy")
		return
	}
	started := time.Now()
	no := false
	report, e := h.verifier.Verify(r.Context(), task, &no)
	if e != nil {
		h.reject(w, 503, "verification_unavailable")
		return
	}
	elapsed := time.Since(started).Seconds()
	h.mu.Lock()
	h.counts[report["status"].(string)]++
	h.duration += elapsed
	_ = json.NewEncoder(h.log).Encode(map[string]any{"event": "verification", "request_id": id, "status": report["status"], "duration_seconds": elapsed})
	h.mu.Unlock()
	jsonResponse(w, 200, report)
}
func OpenAPI() map[string]any {
	report, _ := schemas.Document("report")
	return map[string]any{"openapi": "3.1.0", "info": map[string]any{"title": "Aivact", "version": aivact.Version}, "components": map[string]any{"securitySchemes": map[string]any{"bearerAuth": map[string]any{"type": "http", "scheme": "bearer"}}}, "paths": map[string]any{"/v1/tasks/{task_id}/verify": map[string]any{"post": map[string]any{"operationId": "verify_task", "security": []any{map[string]any{"bearerAuth": []any{}}}, "parameters": []any{map[string]any{"name": "task_id", "in": "path", "required": true, "schema": map[string]any{"type": "string", "pattern": "^[a-f0-9]{32}$"}}}, "responses": map[string]any{"200": map[string]any{"description": "Verification report; inspect status", "content": map[string]any{"application/json": map[string]any{"schema": report}}}, "401": map[string]any{"description": "Unauthorized"}, "413": map[string]any{"description": "Request body not allowed"}, "422": map[string]any{"description": "Invalid task identifier"}, "503": map[string]any{"description": "Busy or unavailable"}}}}}}
}
