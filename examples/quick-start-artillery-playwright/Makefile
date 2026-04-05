.PHONY: tracetest-docker-image
tracetest-docker-image: ## Build kubeshop/tracetest:dev from the tracetest monorepo root (goreleaser + web build).
	@command -v go >/dev/null 2>&1 || { \
		printf '%s\n' 'go not found on PATH. Install Go 1.21+ (https://go.dev/dl/) — goreleaser runs go mod tidy and compiles the server.'; \
		exit 1; \
	}
	$(MAKE) -C ../.. build-docker
