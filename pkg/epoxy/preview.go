package epoxy

import (
	"net/http"
)

const previewCookie = "__Host-codemcp-preview"

func previewHandler(preview, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie(previewCookie); err == nil {
			preview.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
