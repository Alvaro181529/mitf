package handlers

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// TestCORSMiddlewarePerformanceHeaders valida que las respuestas HTTP incluyan
// las cabeceras de observabilidad de rendimiento X-Response-Time-Ms, Server-Timing y X-Cache.
func TestCORSMiddlewarePerformanceHeaders(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Cache", "HIT")
		sendJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	})

	wrapped := CORSMiddleware(inner)
	req := httptest.NewRequest(http.MethodGet, "/api/logs?page=1&limit=50", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Código HTTP esperado 200, obtenido %d", rr.Code)
	}

	respTime := rr.Header().Get("X-Response-Time-Ms")
	if respTime == "" {
		t.Fatalf("Falta cabecera X-Response-Time-Ms")
	}
	if ms, err := strconv.ParseFloat(respTime, 64); err != nil || ms < 0 {
		t.Errorf("Valor X-Response-Time-Ms inválido: %q", respTime)
	}

	serverTiming := rr.Header().Get("Server-Timing")
	if !strings.HasPrefix(serverTiming, "app;dur=") {
		t.Errorf("Cabecera Server-Timing inesperada: %q", serverTiming)
	}

	expose := rr.Header().Get("Access-Control-Expose-Headers")
	for _, hdr := range []string{"X-Response-Time-Ms", "Server-Timing", "X-Cache"} {
		if !strings.Contains(expose, hdr) {
			t.Errorf("Access-Control-Expose-Headers debe exponer %s, valor=%q", hdr, expose)
		}
	}
}
