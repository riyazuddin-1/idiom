package request

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

type contextKey string

func Set(r *http.Request, key string, value any) *http.Request {
	ctx := context.WithValue(r.Context(), contextKey(key), value)
	return r.WithContext(ctx)
}

func Get(r *http.Request, key string) any {
	return r.Context().Value(contextKey(key))
}

func Body[T any](r *http.Request) BodyResult[T] {
	var result T
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return BodyResult[T]{Err: err}
	}

	err = json.Unmarshal(body, &result)

	return BodyResult[T]{
		Data: result,
		Err:  err,
	}
}

func Query(r *http.Request, key string) string {
	return r.URL.Query().Get(key)
}

func GetPagination(r *http.Request) *Pagination {
	query := r.URL.Query()
	page := 1
	limit := 20

	if value := query.Get("page"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if value := query.Get("limit"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	return &Pagination{
		Page:   page,
		Limit:  limit,
		Offset: (page - 1) * limit,
	}
}
