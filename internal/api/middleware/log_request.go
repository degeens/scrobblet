package middleware

import (
	"log/slog"
	"net"
	"net/http"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func LogRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proto := r.Proto
		method := r.Method
		uri := r.URL.EscapedPath() // Omit query parameters to keep authorization codes and tokens out of logs

		ip := r.RemoteAddr
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			ip = host
		}

		statusRecorder := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(statusRecorder, r)

		slog.Info("Received request", "proto", proto, "method", method, "uri", uri, "status", statusRecorder.status, "ip", ip)
	})
}
