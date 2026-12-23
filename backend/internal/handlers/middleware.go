package handlers

import (
	"fmt"
	"net/http"
	"time"
)

// timingResponseWriter garantiza que las cabeceras de latencia (X-Response-Time-Ms, Server-Timing)
// se inyecten justo antes de escribir el estado HTTP (US-16).
type timingResponseWriter struct {
	http.ResponseWriter
	start       time.Time
	wroteHeader bool
}

func (tw *timingResponseWriter) WriteHeader(statusCode int) {
	if !tw.wroteHeader {
		durMs := float64(time.Since(tw.start).Microseconds()) / 1000.0
		tw.Header().Set("X-Response-Time-Ms", fmt.Sprintf("%.2f", durMs))
		tw.Header().Set("Server-Timing", fmt.Sprintf("app;dur=%.2f", durMs))
		tw.wroteHeader = true
	}
	tw.ResponseWriter.WriteHeader(statusCode)
}

func (tw *timingResponseWriter) Write(b []byte) (int, error) {
	if !tw.wroteHeader {
		tw.WriteHeader(http.StatusOK)
	}
	return tw.ResponseWriter.Write(b)
}

// CORSMiddleware envuelve un http.Handler para habilitar cabeceras CORS y telemetría de rendimiento (US-16).
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Idempotency-Key, X-Requested-With, Accept, Origin, Cache-Control, Pragma")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type, Content-Disposition, X-Response-Time-Ms, Server-Timing, X-Cache, X-Attachment-SHA256")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		tw := &timingResponseWriter{
			ResponseWriter: w,
			start:          time.Now(),
		}
		next.ServeHTTP(tw, r)
	})
}
