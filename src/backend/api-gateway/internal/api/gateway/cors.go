package gateway

import "net/http"

// CORS lets the frontend, served from another origin (https://localhost vs
// https://localhost:8090), call the REST API from the browser.
//
// Only origins in allowed get CORS headers; for any other origin the request
// still runs, but the browser refuses to hand the response to the page.
// Credentials are allowed because the refresh token travels as a cookie, which
// is also why the origin is echoed rather than "*".
//
// It must wrap the JWT and rate-limit middleware: a preflight carries no
// Authorization header and must not be rejected or counted.
func CORS(allowed []string, next http.Handler) http.Handler {
	origins := make(map[string]struct{}, len(allowed))
	for _, o := range allowed {
		origins[o] = struct{}{}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Add("Vary", "Origin")

		origin := r.Header.Get("Origin")
		if _, ok := origins[origin]; !ok {
			next.ServeHTTP(w, r)
			return
		}

		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
