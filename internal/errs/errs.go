package errs

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidTokenOrExpired = status.Error(codes.Unauthenticated, "Invalid token or expired")
	ErrInternalServer        = status.Error(codes.Internal, "Internal Server Error")
	ErrPermissionDenied      = status.Error(codes.PermissionDenied, "Don't have access")
)
