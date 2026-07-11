package transport

import (
	"time"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/retry"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
	gatewayAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/gateway/authentication/v1"
	"neupaneanish.com.np/desktop/internal/token"
)

const (
	retryMax     = 3
	retryBackoff = 100 * time.Millisecond
)

func NewOptions(
	tokenManager *token.Token,
) ([]grpc.DialOption, error) {
	retryOptions := []retry.CallOption{
		retry.WithMax(retryMax),
		retry.WithBackoff(retry.BackoffExponential(retryBackoff)),
	}

	externalEndpoints := map[string]struct{}{
		externalAuthenticationv1.AuthenticationService_Register_FullMethodName:                  {},
		externalAuthenticationv1.AuthenticationService_Login_FullMethodName:                     {},
		externalAuthenticationv1.AuthenticationService_LoginTwoFactor_FullMethodName:            {},
		externalAuthenticationv1.AuthenticationService_ForgetPassword_FullMethodName:            {},
		externalAuthenticationv1.AuthenticationService_Verification_FullMethodName:              {},
		externalAuthenticationv1.AuthenticationService_ResetPassword_FullMethodName:             {},
		externalAuthenticationv1.AuthenticationService_AccountVerification_FullMethodName:       {},
		externalAuthenticationv1.AuthenticationService_ResendAccountVerification_FullMethodName: {},
	}

	gatewayEndpoints := map[string]struct{}{
		gatewayAuthenticationv1.AuthenticationService_ChangePassword_FullMethodName:         {},
		gatewayAuthenticationv1.AuthenticationService_VerifyChangePassword_FullMethodName:   {},
		gatewayAuthenticationv1.AuthenticationService_ConfirmChangePassword_FullMethodName:  {},
		gatewayAuthenticationv1.AuthenticationService_EnableTwoFactor_FullMethodName:        {},
		gatewayAuthenticationv1.AuthenticationService_VerifyTwoFactor_FullMethodName:        {},
		gatewayAuthenticationv1.AuthenticationService_ConfirmTwoFactor_FullMethodName:       {},
		gatewayAuthenticationv1.AuthenticationService_DeleteTwoFactor_FullMethodName:        {},
		gatewayAuthenticationv1.AuthenticationService_ConfirmDeleteTwoFactor_FullMethodName: {},
	}

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			retry.UnaryClientInterceptor(retryOptions...),
			NewAuthUnaryInterceptor(tokenManager, externalEndpoints, gatewayEndpoints),
		),
		grpc.WithChainStreamInterceptor(
			retry.StreamClientInterceptor(retryOptions...),
			NewAuthStreamInterceptor(tokenManager, externalEndpoints, gatewayEndpoints),
		),
	}
	return opts, nil
}
