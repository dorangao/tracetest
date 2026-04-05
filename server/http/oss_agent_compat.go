package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

// ossAgentCompatJWT is a minimal JWT for @tracetest/client: decodable payload with org/env claims (unused by OSS API auth).
const ossAgentCompatJWT = "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJvcmdhbml6YXRpb25faWQiOiIiLCJlbnZpcm9ubWVudF9pZCI6IiJ9."

func ossAgentTokenExchangeHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"jwt": ossAgentCompatJWT})
}

// RegisterOSSAgentCompatRoutes registers routes required by @tracetest/client against an OSS server:
// GET …/api/tokens/{token}/exchange
func RegisterOSSAgentCompatRoutes(router *mux.Router, pathPrefix string) {
	p := strings.TrimSuffix(pathPrefix, "/")
	pattern := "/api/tokens/{token}/exchange"
	if p != "" {
		pattern = p + pattern
	}
	router.HandleFunc(pattern, ossAgentTokenExchangeHandler).Methods(http.MethodGet)
}
