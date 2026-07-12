package utils

import (
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	CtxTimeout = 5 * time.Second
)

func ErrorMapToJSON(err error) error {
	st := status.Convert(err)

	return ErrorString(st.Code(), st.Message())
}

func ErrorString(code codes.Code, message string) error {
	return fmt.Errorf(`{"code": %d, "message": %q}`, code, message)
}
