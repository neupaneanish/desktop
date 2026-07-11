package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/status"
	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
	"neupaneanish.com.np/desktop/internal/utils"
)

func (s *ExternalAuthenticationService) Verification(
	req *externalAuthenticationv1.VerificationRequest,
) (*externalAuthenticationv1.VerificationResponse, error) {
	ctx, cancel := context.WithTimeout(s.ctx, utils.CtxTimeout)
	defer cancel()

	res, err := s.client.Verification(ctx, req)
	if err != nil {
		return nil, errors.New(status.Convert(err).Message())
	}

	return res, nil
}
