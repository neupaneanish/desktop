package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/status"
	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
	"neupaneanish.com.np/desktop/internal/utils"
)

type LoginResponse struct {
	TwoFactor    string `json:"twoFactor"`
	Verification string `json:"verification"`
}

func (s *ExternalAuthenticationService) Login(
	req *externalAuthenticationv1.LoginRequest,
) (*LoginResponse, error) {
	ctx, cancel := context.WithTimeout(s.ctx, utils.CtxTimeout)
	defer cancel()

	response, err := s.client.Login(ctx, req)
	if err != nil {
		return nil, errors.New(status.Convert(err).Message())
	}

	loginResponse := &LoginResponse{}

	switch res := response.GetResponse().(type) {
	case *externalAuthenticationv1.LoginResponse_Token:
		if setErr := s.tokenManager.SetToken(res.Token); setErr != nil {
			return nil, errors.New(setErr.Error())
		}
	case *externalAuthenticationv1.LoginResponse_Totp:
		loginResponse.TwoFactor = res.Totp
	case *externalAuthenticationv1.LoginResponse_Verification:
		loginResponse.Verification = res.Verification
	default:
		return nil, errors.New("something went wrong")
	}

	return loginResponse, nil
}
