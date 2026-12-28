package auth

import (
	"context"
	"time"
)

type Principal struct {
	ID        int
	Username  string
	Role      string
	CreatedAt time.Time
}

type ctxKey int

const principalKey ctxKey = 0

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}
