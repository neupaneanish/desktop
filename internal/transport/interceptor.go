package transport

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"neupaneanish.com.np/desktop/internal/errs"
	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
	"neupaneanish.com.np/desktop/internal/token"
	"neupaneanish.com.np/desktop/internal/utils"
)

func authInterceptor(
	ctx context.Context,
	tokenManager *token.Token,
	external,
	gateway map[string]struct{},
	client *grpc.ClientConn,
	fullMethod string,
) (context.Context, error) {
	if isRefreshEndpoint(fullMethod) {
		return ctx, nil
	}

	refreshStr, expired := tokenManager.NeedRefresh()
	if expired {
		if refreshStr == "" {
			tokenManager.Delete(true)
			return ctx, errs.ErrInvalidTokenOrExpired
		}
		refreshCtx, cancel := context.WithTimeout(ctx, utils.CtxTimeout)
		defer cancel()

		authClient := externalAuthenticationv1.NewAuthenticationServiceClient(client)

		res, err := authClient.Refresh(refreshCtx, &externalAuthenticationv1.RefreshRequest{Refresh: refreshStr})
		if err != nil {
			tokenManager.Delete(true)
			return nil, err
		}
		setErr := tokenManager.SetToken(res.GetToken())
		if setErr != nil {
			return nil, setErr
		}
	}

	_, isExternalEndpoint := external[fullMethod]
	_, isGatewayEndpoint := gateway[fullMethod]

	access := tokenManager.GetAccess()
	refresh := tokenManager.GetRefresh()
	expiredAt := tokenManager.GetExpireAt().IsZero()

	isAuth := access != "" && refresh != "" && !expiredAt

	switch {
	case isGatewayEndpoint:
		if isAuth {
			return setMetadata(ctx, access), nil
		}
		return ctx, errs.ErrPermissionDenied
	case isExternalEndpoint:
		if isAuth {
			return ctx, errs.ErrPermissionDenied
		}
		return ctx, nil
	default:
		return ctx, errs.ErrPermissionDenied
	}
}

func isRefreshEndpoint(fullMethod string) bool {
	return fullMethod == externalAuthenticationv1.AuthenticationService_Refresh_FullMethodName
}

func setMetadata(ctx context.Context, access string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+access)
}

func NewAuthUnaryInterceptor(
	tokenManager *token.Token,
	external,
	gateway map[string]struct{},
) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		newCtx, err := authInterceptor(ctx, tokenManager, external, gateway, cc, method)
		if err != nil {
			return err
		}
		return invoker(newCtx, method, req, reply, cc, opts...)
	}
}

func NewAuthStreamInterceptor(
	tokenManager *token.Token,
	external,
	gateway map[string]struct{},
) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		newCtx, err := authInterceptor(ctx, tokenManager, external, gateway, cc, method)
		if err != nil {
			return nil, err
		}
		return streamer(newCtx, desc, cc, method, opts...)
	}
}
