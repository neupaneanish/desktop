package service

import (
	"context"

	"google.golang.org/grpc/codes"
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
		return nil, utils.ErrorMapToJSON(err)
	}

	forgetPasswordResponse := &ForgetPasswordResponse{}

	switch response := res.GetResponse().(type) {
	case *externalAuthenticationv1.ForgetPasswordResponse_Session:
		forgetPasswordResponse.Session = response.Session
	case *externalAuthenticationv1.ForgetPasswordResponse_Verification:
		forgetPasswordResponse.Verification = response.Verification
	default:
		return nil, utils.ErrorString(codes.Unknown, "Something went wrong")
	}

	return forgetPasswordResponse, nil
}
