package middleware

import (
	"context"
	"net/http"
	"strings"
)

// PublicAPIEndpointKey carries the public base URL of the HTTP API (e.g. http://localhost:11633/api),
// including server path prefix when set, so OSS clients like @tracetest/client can reach /version.json and exchange tokens.
type publicAPIEndpointKey struct{}

// PublicAPIEndpoint returns middleware that stores the request-derived API base URL in context.
func PublicAPIEndpoint(pathPrefix string) func(http.Handler) http.Handler {
	prefix := strings.TrimSuffix(pathPrefix, "/")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			proto := "http"
			if r.TLS != nil {
				proto = "https"
			}
			if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
				proto = p
			}

			apiBase := proto + "://" + r.Host
			if prefix != "" {
				apiBase += prefix
			}
			apiBase += "/api"

			ctx := context.WithValue(r.Context(), publicAPIEndpointKey{}, apiBase)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// PublicAPIEndpointFromContext returns the API base URL set by PublicAPIEndpoint, or empty when unset.
func PublicAPIEndpointFromContext(ctx context.Context) string {
	v := ctx.Value(publicAPIEndpointKey{})
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
