package handler

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

func ProtectWrites(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		WriteJSON(response, http.StatusForbidden, errorResponse{
			Code:    "cross_origin",
			Message: "Изменять данные можно только со страницы приложения.",
		})
	}))
	return protection.Handler(next)
}

func WithRequest(next http.HandlerFunc) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		query, err := url.ParseQuery(request.URL.RawQuery)
		if err != nil || query.Has("") {
			WriteValidationError(response, "query")
			return
		}
		isList := (request.Method == http.MethodGet || request.Method == http.MethodHead) && request.PathValue("id") == ""
		if !isList && len(query) > 0 {
			WriteValidationError(response, "query")
			return
		}
		ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
		defer cancel()
		next(response, request.WithContext(ctx))
	}
}
