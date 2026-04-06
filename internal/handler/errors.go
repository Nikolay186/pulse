package handler

import (
	"errors"
	"net/http"
	"pulse/internal/domain"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func domainErrorToHTTP(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrDuplicate):
		return http.StatusConflict, "event already exists"
	case errors.Is(err, domain.ErrInvalidInput):
		return http.StatusBadRequest, "invalid input data"
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "not found"
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func grpcErrorToHTTP(err error) (int, string) {
	st, _ := status.FromError(err)
	switch st.Code() {
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout, "service timed out"
	default:
		return http.StatusInternalServerError, "failed to process request"
	}
}
