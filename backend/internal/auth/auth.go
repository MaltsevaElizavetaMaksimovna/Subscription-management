package auth

import (
	"context"

	"github.com/google/uuid"
)

// Principal — аутентифицированный субъект запроса; кладётся в контекст middleware аутентификации.
type Principal struct {
	UserID    uuid.UUID
	SessionID uuid.UUID // sid = family_id цепочки refresh
	Guest     bool
}

type principalKey struct{}

// ContextWithPrincipal возвращает контекст с Principal.
func ContextWithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFromContext достаёт Principal; ok=false, если запрос не аутентифицирован.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}
