package request

type Pagination struct {
	Page   int `json:"page"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type BodyResult[T any] struct {
	Data T
	Err  error
}
