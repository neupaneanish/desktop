package service

import (
	"context"

	"google.golang.org/grpc/codes"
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
		return nil, utils.ErrorMapToJSON(err)
	}

	loginResponse := &LoginResponse{}

	switch res := response.GetResponse().(type) {
	case *externalAuthenticationv1.LoginResponse_Token:
		if setErr := s.tokenManager.SetToken(res.Token); setErr != nil {
			return nil, utils.ErrorString(codes.Internal, "Application setup error. Contact support.")
		}
	case *externalAuthenticationv1.LoginResponse_Totp:
		loginResponse.TwoFactor = res.Totp
	case *externalAuthenticationv1.LoginResponse_Verification:
		loginResponse.Verification = res.Verification
	default:
		return nil, utils.ErrorString(codes.Unknown, "Something went wrong")
	}

	return loginResponse, nil
}
