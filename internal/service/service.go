package service

import (
	"context"

	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
	gatewayAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/gateway/authentication/v1"
	"neupaneanish.com.np/desktop/internal/token"
)

type ExternalAuthenticationService struct {
	ctx          context.Context
	tokenManager *token.Token
	client       externalAuthenticationv1.AuthenticationServiceClient
}

type GatewayAuthenticationService struct {
	ctx          context.Context
	tokenManager *token.Token
	client       gatewayAuthenticationv1.AuthenticationServiceClient
}

func NewExternalAuthenticationService(
	ctx context.Context,
	tokenManager *token.Token,
	externalAuthenticationServiceClient externalAuthenticationv1.AuthenticationServiceClient,
) *ExternalAuthenticationService {
	return &ExternalAuthenticationService{
		ctx:          ctx,
		tokenManager: tokenManager,
		client:       externalAuthenticationServiceClient,
	}
}

func NewGatewayAuthenticationService(
	ctx context.Context,
	tokenManager *token.Token,
	gatewayAuthenticationServiceClient gatewayAuthenticationv1.AuthenticationServiceClient,
) *GatewayAuthenticationService {
	return &GatewayAuthenticationService{
		ctx:          ctx,
		tokenManager: tokenManager,
		client:       gatewayAuthenticationServiceClient,
	}
}
