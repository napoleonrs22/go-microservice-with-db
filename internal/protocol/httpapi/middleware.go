package httpapi

import (
	"net/http"

	"github.com/napoleonrs22/go-microservice-with-db/internal/domain"
)

func RequestIDMiddleware(genId domain.IDGenerator) func(http.Handler) http.Handler {
	return  func(next http.Handler) http.Handler {
		return  http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := genId.NewID()
			w.Header().Set(RequestIDHeader, requestID)
			ctx := WithRequestIDContext(r.Context(), requestID)
			next.ServeHTTP(w,r.WithContext(ctx))
		})
	}

}