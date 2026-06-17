// Package common
package common

type BaseResponseBody[T any] struct {
	Data    T      `json:"data"`
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type BulkResponse[T any] struct {
	Body struct {
		BaseResponseBody[T]
		Pagination *Pagination `json:"pagination,omitempty"`
	}
}

type SingleResponse[T any] struct {
	Body BaseResponseBody[T]
}
