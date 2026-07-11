package transport

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync/atomic"

	"google.golang.org/grpc"
	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
	gatewayAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/gateway/authentication/v1"
	"neupaneanish.com.np/desktop/internal/service"
	"neupaneanish.com.np/desktop/internal/token"
)

type Client struct {
	conn         *grpc.ClientConn
	ExternalAuth *service.ExternalAuthenticationService
	GatewayAuth  *service.GatewayAuthenticationService
}

func NewTransport(ctx context.Context, tokenManager *token.Token) (*Client, error) {
	apiURL := os.Getenv("API_URL")
	if strings.TrimSpace(apiURL) == "" {
		return nil, errors.New("environment variable API_URL is required")
	}

	var clientConn atomic.Pointer[grpc.ClientConn]

	opts, err := NewOptions(tokenManager)
	if err != nil {
		return nil, err
	}

	client, clientErr := grpc.NewClient(
		apiURL,
		opts...,
	)

	clientConn.Store(client)

	if clientErr != nil {
		return nil, clientErr
	}

	externalAuthenticationServiceClient := externalAuthenticationv1.NewAuthenticationServiceClient(client)
	gatewayAuthenticationServiceClient := gatewayAuthenticationv1.NewAuthenticationServiceClient(client)

	return &Client{
		conn:         client,
		ExternalAuth: service.NewExternalAuthenticationService(ctx, tokenManager, externalAuthenticationServiceClient),
		GatewayAuth:  service.NewGatewayAuthenticationService(ctx, tokenManager, gatewayAuthenticationServiceClient),
	}, nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
