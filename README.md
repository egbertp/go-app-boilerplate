# Boilerplate for a Go application

A minimal, dependency-light starting point for a Go HTTP service. It uses only
the standard library `net/http` for routing and middleware, so there is no web
framework to learn or migrate away from later.

Originally inspired by [Sriniously](https://www.youtube.com/@sriniously)'s
[Build a Production-grade Boilerplate in Go from Scratch](https://youtu.be/E4CSP_KixPM?si=lomwyc7cmE7ADYeC),
then trimmed down and moved off Echo onto the standard library.

## What's included

- **`net/http` only** — routing via the Go 1.22+ `ServeMux` method patterns
  (e.g. `GET /status`), middleware as plain `func(http.Handler) http.Handler`.
- **Config** — environment-based via [koanf](https://github.com/knadh/koanf),
  with defaults and struct-tag validation.
- **Structured logging** — [zerolog](https://github.com/rs/zerolog), console in
  dev and JSON in production, with a request-scoped logger carrying the request ID.
- **Middleware** — request ID, request logging, panic recovery, CORS, secure headers.
- **Typed handlers** — a generic `handler.Handle[Req, Res]` wrapper that decodes,
  validates, and serializes for you (see `internal/handler/example.go`).
- **Structured errors** — `internal/errs` with field-level validation detail.
- **API docs** — Stoplight Elements served at `/docs`.

### Layout

```
cmd/go-app-boilerplate/   entry point, wiring, graceful shutdown
internal/
  config/                 env config + validation
  logger/                 zerolog setup
  server/                 *http.Server lifecycle
  router/                 routes + middleware chain
  middleware/             net/http middleware + context helpers
  handler/                handlers + response/error helpers + generic wrapper
  errs/                   HTTP error type + constructors
  validation/             JSON decode + validate
static/                   docs page and example OpenAPI specs
```

## Getting started

### Prerequisites
- Go 1.22+ (developed on 1.26)

### Run

```shell
git clone https://github.com/egbertp/go-app-boilerplate.git
cd go-app-boilerplate
cp .env.sample .env   # optional; sensible defaults are built in
make run
```

The API is served at `http://localhost:8080`; docs at `http://localhost:8080/docs`.

Common tasks: `make test`, `make vet`, `make build`, `make fmt`.

## Trying it out

```shell
curl -s http://localhost:8080/status | jq
```

```json
{
  "status": "ok",
  "env": "local",
  "uptime": "12s",
  "time": "2026-05-23T16:30:25.24811Z"
}
```

The example endpoint shows decoding + validation:

```shell
curl -s -X POST http://localhost:8080/api/v1/greet -d '{"name":"Ada"}'
# {"message":"Hello, Ada!"}

curl -s -X POST http://localhost:8080/api/v1/greet -d '{"name":"A"}'
# {"code":"BAD_REQUEST","message":"Validation failed","status":400,...
#  "errors":[{"field":"name","error":"must be at least 2 characters"}]}
```

Delete `internal/handler/example.go` and its route in `internal/router/router.go`
once you start building your own endpoints.



## References

* [Github sriniously / go-boilerplate](https://github.com/sriniously/go-boilerplate)
* [Youtube - Build a Production-grade Boilerplate in Go from Scratch](https://youtu.be/E4CSP_KixPM?si=lomwyc7cmE7ADYeC)
* [Github - stoplightio / elements](https://github.com/stoplightio/elements) || [Spotlight Elements demo - has example API specs](https://elements-demo.stoplight.io/)
* [prism - Turn any OpenAPI2/3 and Postman Collection file into an API server with mocking, transformations and validations.](https://github.com/stoplightio/prism)
* [OpenAPI 3.0 vs. OpenAPI 3.1: What’s Changed and Why It’s Important](https://document360.com/blog/openapi-3-0-vs-openapi-3-1/)
