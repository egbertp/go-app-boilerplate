# Boilerplate for GoLang appliation

A production-ready Go backend service built with Echo framework, featuring clean architecture, comprehensive middleware, distributed tracing and health checks.

This project is heavily inspired by the work of [Sriniously](https://www.youtube.com/@sriniously). Thanks for explaining _what_ you did in [Build a Production-grade Boilerplate in Go from Scratch on Youtube](https://youtu.be/E4CSP_KixPM?si=lomwyc7cmE7ADYeC)]

## Architecture Overview

This backend follows clean architecture principles with clear separation of concerns:

### Core Framework
- **Echo v4**: High-performance, minimalist web framework
- **Clean Architecture**: Handlers → Services → Repositories → Models
- **Dependency Injection**: Constructor-based DI for testability

### Observability
- **Structured Logging**: JSON logs with Zerolog
- **Request Tracing**: Distributed tracing support
- **Health Checks**: Readiness and liveness endpoints
- **Custom Metrics**: Business-specific monitoring

## Getting started

### Prerequisites
- Go 1.24+

### Installation

1. Clone the repository:

```shell
git clone https://github.com/egbertp/go-app-boilerplate.git
cd go-app-boilerplate
```

2. Install dependencies:

```shell
go mod download
```

3. Set up environment variables:

```shell
cp .env.sample .env
# Edit apps/backend/.env with your configuration
```

4. Start the development server:

```shell
env $(grep -v '^#' .env | xargs) go run cmd/go-app-boilerplate/main.go
```

The API will be available at `http://localhost:8080`
API documentation will be available via `http://localhost:8080/docs`


## Testing

```shell
curl -s http://localhost:8080/status | jq
```

```json
{
  "checks": {
    "database": {
      "response_time": "333ns",
      "status": "healthy"
    }
  },
  "environment": "local",
  "status": "healthy",
  "timestamp": "2026-05-04T11:13:38.675186Z"
}
```



## References

* [Github sriniously / go-boilerplate](https://github.com/sriniously/go-boilerplate)
* [Youtube - Build a Production-grade Boilerplate in Go from Scratch](https://youtu.be/E4CSP_KixPM?si=lomwyc7cmE7ADYeC)
* [Github - stoplightio / elements](https://github.com/stoplightio/elements) || [Spotlight Elements demo - has example API specs](https://elements-demo.stoplight.io/)
* [prism - Turn any OpenAPI2/3 and Postman Collection file into an API server with mocking, transformations and validations.](https://github.com/stoplightio/prism)
* [OpenAPI 3.0 vs. OpenAPI 3.1: What’s Changed and Why It’s Important](https://document360.com/blog/openapi-3-0-vs-openapi-3-1/)
