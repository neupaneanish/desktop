package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/status"
	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
	"neupaneanish.com.np/desktop/internal/utils"
)

type ForgetPasswordResponse struct {
	Session      string `json:"session"`
	Verification string `json:"verification"`
}

func (s *ExternalAuthenticationService) ForgetPassword(
	req *externalAuthenticationv1.ForgetPasswordRequest,
) (*ForgetPasswordResponse, error) {
	ctx, cancel := context.WithTimeout(s.ctx, utils.CtxTimeout)
	defer cancel()

	res, err := s.client.ForgetPassword(ctx, req)
	if err != nil {
		return nil, errors.New(status.Convert(err).Message())
	}

	forgetPasswordResponse := &ForgetPasswordResponse{}

	switch response := res.GetResponse().(type) {
	case *externalAuthenticationv1.ForgetPasswordResponse_Session:
		forgetPasswordResponse.Session = response.Session
	case *externalAuthenticationv1.ForgetPasswordResponse_Verification:
		forgetPasswordResponse.Verification = response.Verification
	default:
		return nil, errors.New("somethings went wrong")
	}

	return forgetPasswordResponse, nil
}
