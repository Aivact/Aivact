package remoteauth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/pkg/controlledwrite"
	"github.com/modelcontextprotocol/go-sdk/auth"
)

func executionHandler(store *controlledwrite.Store, allow map[string]map[string]bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Method not allowed", 405)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "JSON required", 415)
			return
		}
		b, e := io.ReadAll(io.LimitReader(r.Body, 257))
		if e != nil || len(b) > 256 {
			http.Error(w, "Invalid request", 400)
			return
		}
		value, e := jsonutil.Decode(b)
		m, ok := value.(map[string]any)
		if e != nil || !ok || len(m) != 1 {
			http.Error(w, "Invalid request", 400)
			return
		}
		id, ok := m["approval_id"].(string)
		info := auth.TokenInfoFromContext(r.Context())
		if !ok || info == nil || !allow[info.UserID][id] {
			http.Error(w, "Access denied", 403)
			return
		}
		receipt, e := store.Execute(r.Context(), id)
		w.Header().Set("Content-Type", "application/json")
		if e != nil {
			code, status := 503, "unknown"
			if errors.Is(e, controlledwrite.ErrDenied) {
				code, status = 409, "denied"
			} else if errors.Is(e, controlledwrite.ErrStale) {
				code, status = 409, "stale"
			} else if errors.Is(e, controlledwrite.ErrRequest) {
				code, status = 422, "unsupported"
			}
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]any{"execution": status, "status_code": 2})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"execution": "committed", "receipt": receipt})
	})
}
