# Tracetest + Artillery + Playwright

Single Docker Compose stack: **open-source Tracetest** (`kubeshop/tracetest`), **Pokeshop** demo app, **OpenTelemetry Collector**, **Jaeger**, and (optional profile) **Artillery + Playwright** with [`@tracetest/playwright`](https://www.npmjs.com/package/@tracetest/playwright).

For more detail, see the [Artillery + Playwright recipe](https://docs.tracetest.io/examples-tutorials/recipes/running-playwright-performance-tests-with-artillery-and-tracetest) (conceptual); this folder runs **Tracetest on port 11633** instead of Tracetest Cloud.

### Which Tracetest image?

Compose uses **`kubeshop/tracetest:${TAG:-latest}`** with **`pull_policy: missing`** (override with **`TRACETEST_PULL_POLICY=always`** if you want every `up` to hit the registry). That way **`TAG=dev`** uses your **locally built** image: `pull_policy: always` would always try Docker Hub, where `:dev` does not exist.

If you need the **server built from this repository** (unreleased fixes, OSS API routes used by `@tracetest/playwright`, or local changes), build and tag **`kubeshop/tracetest:dev`**, then pin Compose:

```bash
make tracetest-docker-image   # runs `make build-docker` at repo root (see root Makefile)
export TAG=dev                # or add TAG=dev to a .env next to docker-compose.yml
docker compose up -d
```

For **`TAG=latest`**, refresh from Hub periodically: **`docker compose pull tracetest`** (then `up -d`).

## Prerequisites

- Docker Compose v2
- **Node.js [22.13+](https://www.npmjs.com/package/artillery)** for local `npm test` (Artillery 2.0.30+). Older Artillery (e.g. 2.0.19) fails on newer Node with `@oclif` errors like `run is not a artillery command` / `Cannot read properties of undefined (reading 'prototype')`.
- **Go [1.21+](https://go.dev/dl/)** on your `PATH` when you run **`make tracetest-docker-image`**. Goreleaser runs `go mod tidy` and compiles the Tracetest server; without `go`, the build fails with `exec: "go": executable file not found in $PATH`.
- **GoReleaser Pro [v2.0.1-pro](https://github.com/goreleaser/goreleaser-pro/releases/tag/v2.0.1-pro)** on your `PATH` only if you run **`make tracetest-docker-image`** (repo root `make build-docker`). The root `Makefile` checks this version; no paid licence is required for local snapshot builds.

**Apple Silicon:** Do not force `platform: linux/amd64` on the Tracetest service. The published image is multi-arch (`arm64` + `amd64`); emulating amd64 can crash the Go runtime at startup (`lfstack.push`), so Compose uses your machine’s native architecture.

If **`http://localhost:11633` does not load** and `docker compose logs tracetest` shows `lfstack.push` / `fatal error: lfstack`, you likely have an **amd64 image cached** on an ARM Mac. Fix:

```bash
docker image rm -f kubeshop/tracetest:latest
docker compose pull tracetest
docker compose up -d tracetest
```

## 1. Start the stack

```bash
docker compose up -d
```

Services:

- **Tracetest UI / API:** [http://localhost:11633](http://localhost:11633)
- **Pokeshop API:** [http://localhost:8081](http://localhost:8081)
- **Jaeger UI:** [http://localhost:16686](http://localhost:16686)
- **OTel Collector OTLP:** `4317` (gRPC), `4318` (HTTP)

## 2. API tokens and the OSS server

**There is no “API token” screen in open-source Tracetest** (no Cloud-style org tokens in the UI).

- **Tracetest CLI** detects OSS and **skips OAuth** (`tracetest configure --server-url http://localhost:11633`).
- **`@tracetest/playwright` / `@tracetest/client`** still call **`GET /api/version.*`** and **`GET /api/tokens/{token}/exchange`**. This repo’s Tracetest **server** exposes those for OSS (public `apiEndpoint` on version + a small exchange handler). **`resources/test.ts`** uses **`serverPath: '/api'`** (so the first request hits **`/api/version.json`**, not `/version.json`) and defaults **`TRACETEST_API_TOKEN`** to `oss-local` (any non-empty value works with the exchange route).

If **`kubeshop/tracetest:latest`** on Docker Hub is behind the server in this branch, use **`make tracetest-docker-image`** and **`TAG=dev`** as in [Which Tracetest image?](#which-tracetest-image) above.

## 3. Run the Artillery + Playwright trace test

```bash
docker compose --profile test run --rm tracetest-run
```

Or from the host (after `npm install`, with the stack up):

```bash
npm test
```

Use **`TRACETEST_SERVER_URL=http://localhost:11633`** on the host (Compose sets **`http://tracetest:11633`** inside the test container). Override **`TRACETEST_API_TOKEN`** only if you want a different placeholder than `oss-local`.

Artillery **`target`** is **`http://localhost:8081`** in **`resources/artillery-playwright.yaml`** so **`npm test` on the host** can open the Pokeshop UI. The Compose **`tracetest-run`** service overrides with **`-t http://api:8081`** (the service name is only valid on the Docker network).

## Layout

| File | Role |
|------|------|
| `Makefile` | **tracetest-docker-image** — builds `kubeshop/tracetest:dev` via repo root `make build-docker` |
| `docker-compose.yml` | Tracetest server, Pokeshop, Jaeger, collector, optional test runner |
| `tracetest-config.yaml` | Tracetest Postgres connection |
| `tracetest-provision.yaml` | Provisions Jaeger datastore + defaults |
| `collector.config.yaml` | OTLP in → Jaeger |
| `resources/artillery-playwright.yaml` | Artillery scenario |
| `resources/test.ts` | Playwright flow + Tracetest test definition |
