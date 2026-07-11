package token

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/zalando/go-keyring"
	externalAuthenticationv1 "neupaneanish.com.np/desktop/internal/protobuf/external/authentication/v1"
)

type Token struct {
	ctx     context.Context
	appName string
	mu      sync.RWMutex

	access          string
	refresh         string
	expireAt        time.Time
	IsAuthenticated bool
	SessionExpired  bool
}

func New(ctx context.Context, appName string) *Token {
	t := &Token{ctx: ctx, appName: appName}
	t.getTokens()
	return t
}

func (t *Token) SetToken(token *externalAuthenticationv1.Token) error {
	if token == nil {
		return errors.New("token data is nil")
	}

	access := token.GetAccess()
	refresh := token.GetRefresh()
	expireAt := token.GetExpireAt().AsTime()
	expireAtStr := expireAt.Format(time.RFC3339)

	if err := keyring.Set(t.appName, "access", access); err != nil {
		return fmt.Errorf("failed to save access token to keyring: %w", err)
	}
	if err := keyring.Set(t.appName, "refresh", refresh); err != nil {
		return fmt.Errorf("failed to save refresh token to keyring: %w", err)
	}

	if err := keyring.Set(t.appName, "expiry", expireAtStr); err != nil {
		return fmt.Errorf("failed to save expiry token to keyring: %w", err)
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.access = access
	t.refresh = refresh
	t.expireAt = expireAt
	t.IsAuthenticated = true
	t.SessionExpired = false

	return nil
}

func (t *Token) getTokens() {
	t.mu.Lock()
	defer t.mu.Unlock()

	access, accessErr := keyring.Get(t.appName, "access")
	refresh, refreshErr := keyring.Get(t.appName, "refresh")
	expiry, expiryErr := keyring.Get(t.appName, "expiry")

	if accessErr != nil || refreshErr != nil || expiryErr != nil {
		t.emptyToken(false)
		return
	}

	parsed, err := time.Parse(time.RFC3339, expiry)
	if err != nil {
		t.emptyToken(false)
		return
	}

	t.access = access
	t.refresh = refresh
	t.expireAt = parsed
	t.IsAuthenticated = true
	t.SessionExpired = false
}

func (t *Token) Delete(sessionExpired bool) {
	_ = keyring.DeleteAll(t.appName)

	t.mu.Lock()
	defer t.mu.Unlock()

	t.emptyToken(sessionExpired)
}

func (t *Token) GetAccess() string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.access
}

func (t *Token) GetRefresh() string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.refresh
}

func (t *Token) GetExpireAt() time.Time {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.expireAt
}

func (t *Token) emptyToken(sessionExpired bool) {
	t.IsAuthenticated = false
	t.SessionExpired = sessionExpired
	t.access = ""
	t.refresh = ""
	t.expireAt = time.Time{}
}

func (t *Token) NeedRefresh() (string, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	isAuth := t.access != "" && t.refresh != "" && !t.expireAt.IsZero()
	if !isAuth {
		return "", false
	}
	return t.GetRefresh(), time.Now().After(t.expireAt)
}
