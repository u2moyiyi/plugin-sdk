package proto

import (
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func statusError(code codes.Code, msg string) error {
	return status.Error(code, msg)
}

func statusErrorf(code codes.Code, format string, a ...interface{}) error {
	return status.Error(code, fmt.Sprintf(format, a...))
}
