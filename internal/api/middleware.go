package api

import (
	"net/http"
	"os"
)

// AuthMiddleware validates API tokens (stub implementation).
func (h *Handlers) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := os.Getenv("DEPLOYIQ_API_KEY")
		if apiKey == "" {
			// No auth configured; allow all requests
			next.ServeHTTP(w, r)
			return
		}

		token := r.Header.Get("Authorization")
		if token != "Bearer "+apiKey {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}
