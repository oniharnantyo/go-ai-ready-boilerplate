// Package http is the HTTP driver adapter: it owns the echo server,
// transport middleware, and the uniform error envelope that every
// response uses.
//
// Layout:
//   - server.go    bootstrap: Server, routes, middleware stack, CORS
//   - errors.go    error envelope + domain/transport error mapping
//   - health/      /healthz and /readyz endpoints (package health)
//   - middleware/  request logging middleware (package middleware)
//   - task/        tasks resource handlers + DTOs (package task)
package http
