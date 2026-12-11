package middleware

import (
	"net/http"
	"slices"
)

type Middleware func(http.Handler) http.Handler

func Chain(middlewares ...Middleware) Middleware {
	return func(h http.Handler) http.Handler {
		for i := range slices.Backward(middlewares) {
			h = middlewares[i](h)
		}
		return h
	}
}
