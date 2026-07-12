package service

import (
	"context"

	"google.golang.org/grpc/codes"
	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
	"neupaneanish.com.np/desktop/internal/utils"
)

type AccountVerificationResponse struct {
	TOTPSession  string `json:"TOTPSession"`
	ResetSession string `json:"resetSession"`
}

func (s *ExternalAuthenticationService) AccountVerification(
	req *externalAuthenticationv1.AccountVerificationRequest,
) (*AccountVerificationResponse, error) {
	ctx, cancel := context.WithTimeout(s.ctx, utils.CtxTimeout)
	defer cancel()

	res, err := s.client.AccountVerification(ctx, req)
	if err != nil {
		return nil, utils.ErrorMapToJSON(err)
	}

	accountVerificationResponse := &AccountVerificationResponse{}

	switch response := res.GetResponse().(type) {
	case *externalAuthenticationv1.AccountVerificationResponse_Token:
		if setErr := s.tokenManager.SetToken(response.Token); setErr != nil {
			return nil, utils.ErrorString(codes.Internal, "Application setup error. Contact support.")
		}
	case *externalAuthenticationv1.AccountVerificationResponse_TotpSession:
		accountVerificationResponse.TOTPSession = response.TotpSession
	case *externalAuthenticationv1.AccountVerificationResponse_ResetSession:
		accountVerificationResponse.ResetSession = response.ResetSession
	default:
		return nil, utils.ErrorString(codes.Unknown, "Something went wrong")
	}

	return accountVerificationResponse, nil
}
