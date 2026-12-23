package adapter

import "context"

type quicHandshakeKey struct{}

// WithQUICHandshake marks a dial that carries a QUIC handshake and nothing after it (MASQUE's
// handshake_detour): an outbound that refuses QUIC because it carries it slowly takes this one.
func WithQUICHandshake(ctx context.Context) context.Context {
	return context.WithValue(ctx, quicHandshakeKey{}, true)
}

// IsQUICHandshake reports whether the dial of ctx was marked by WithQUICHandshake.
func IsQUICHandshake(ctx context.Context) bool {
	marked, _ := ctx.Value(quicHandshakeKey{}).(bool)
	return marked
}
