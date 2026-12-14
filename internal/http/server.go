package http

import (
	"net/http"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http/middleware/compress"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/logger"
)

func NewHTTPServer(addr string, r *HTTPRouter) error {
	routerWithCompression := compress.WithCompression(r.Chi)
	routerWithLogs := logger.WithLogging(routerWithCompression)
	return http.ListenAndServe(addr, routerWithLogs)
}
