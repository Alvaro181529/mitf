package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMRISummaryHandler(t *testing.T) {
	handler := NewMRIHandler(nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/mri/summary", nil)
	w := httptest.NewRecorder()

	handler.SummaryHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Código esperado 200, obtuve %d", resp.StatusCode)
	}

	var jsonResp JSONResponse
	if err := json.NewDecoder(resp.Body).Decode(&jsonResp); err != nil {
		t.Fatalf("Error decodificando respuesta JSON: %v", err)
	}

	if !jsonResp.Success {
		t.Fatalf("Success debería ser true")
	}
}

func TestMRIThermalHandler(t *testing.T) {
	handler := NewMRIHandler(nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/mri/thermal?lines=50", nil)
	w := httptest.NewRecorder()

	handler.ThermalHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Código esperado 200, obtuve %d", resp.StatusCode)
	}
}
