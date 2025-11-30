package handler

import (
	"errors"
	"net/http"

	"workmate/m/pkg/response"
)

var ErrInternalError = errors.New("internal server error")

func NotFound(w http.ResponseWriter, r *http.Request) {
	response.NotFound(w, "not found")
}
