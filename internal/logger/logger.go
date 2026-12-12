package logger

import (
	"log/slog"
	"net/http"
	"time"
)

type loggingWriter struct {
	http.ResponseWriter
	status int
	size   int
}

func (w *loggingWriter) WriteHeader(code int) {

	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *loggingWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.size += n
	return n, err
}

func RequestLogger(logger *slog.Logger, next http.Handler) http.Handler {

	lamda := func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		lw := &loggingWriter{ResponseWriter: w, status: http.StatusOK}
		// Основной обработчик получает нашу обёртку
		next.ServeHTTP(lw, r)

		logger.Info("HTTP request", "uri", r.RequestURI,
			"method", r.Method,
			"duration", time.Since(start),
			"status", lw.status,
			"size", lw.size,
		)

	}

	return http.HandlerFunc(lamda)
}
