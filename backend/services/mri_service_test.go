package services

import (
	"testing"
)

func TestMRIServiceSummaryFallback(t *testing.T) {
	svc := NewMRIService()
	summary, err := svc.GetMRISummary(nil)
	if err != nil {
		t.Fatalf("Error obteniendo resumen MRI con fallback: %v", err)
	}

	if summary.Modality != "MRI" {
		t.Errorf("Modalidad esperada 'MRI', obtuve '%s'", summary.Modality)
	}

	if summary.StaticFieldTesla <= 0 {
		t.Errorf("Campo magnético Tesla debe ser > 0, obtuve %.2f", summary.StaticFieldTesla)
	}

	if summary.ThermalCabinet.TotalReadings == 0 {
		t.Logf("[INFO] Lecturas térmicas en fallback leídas: %d", summary.ThermalCabinet.TotalReadings)
	}
}
