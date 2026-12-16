package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	var reached bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusUnauthorized) // stands in for the JWT check
	})
	h := CORS([]string{"https://localhost"}, next)

	tests := []struct {
		name        string
		method      string
		origin      string
		preflight   bool
		wantStatus  int
		wantReached bool
		wantAllow   string
	}{
		{"preflight from frontend", http.MethodOptions, "https://localhost", true, http.StatusNoContent, false, "https://localhost"},
		{"request from frontend", http.MethodPost, "https://localhost", false, http.StatusUnauthorized, true, "https://localhost"},
		{"preflight from other origin", http.MethodOptions, "https://evil.example", true, http.StatusUnauthorized, true, ""},
		{"no origin (Bruno, curl)", http.MethodPost, "", false, http.StatusUnauthorized, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reached = false
			req := httptest.NewRequest(tt.method, "/api/files", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.preflight {
				req.Header.Set("Access-Control-Request-Method", http.MethodPost)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if reached != tt.wantReached {
				t.Errorf("reached next = %v, want %v", reached, tt.wantReached)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.wantAllow {
				t.Errorf("Allow-Origin = %q, want %q", got, tt.wantAllow)
			}
		})
	}
}
