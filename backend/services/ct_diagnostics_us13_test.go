package services

import (
	"strings"
	"testing"
)

func TestUS13_EnrichedTraceabilityInIncidentEvents(t *testing.T) {
	thresholds := DefaultCTDiagnosticThresholds()
	thresholds.ClutchRecurrenceMinCount = 2

	report, err := AnalyzeCT99Diagnostics(sampleUS04ToUS08Log, "gesys_ct99.log", thresholds)
	if err != nil {
		t.Fatalf("AnalyzeCT99Diagnostics retornó error: %v", err)
	}

	// 1. Verificar campos enriquecidos de trazabilidad en evento de Filtro B (US-06 -> US-13)
	if len(report.Cases.FiltroBAborto.Episodes) == 0 || len(report.Cases.FiltroBAborto.Episodes[0].Events) == 0 {
		t.Fatalf("US-13 esperaba eventos de Filtro B en el reporte")
	}
	fbEv := report.Cases.FiltroBAborto.Episodes[0].Events[0]
	if fbEv.SourceFilename != "gesys_ct99.log" {
		t.Errorf("US-13 SourceFilename esperado='gesys_ct99.log', obtenido=%q", fbEv.SourceFilename)
	}
	if len(fbEv.FileSHA256) != 64 {
		t.Errorf("US-13 FileSHA256 esperado de 64 hex chars, obtenido=%q", fbEv.FileSHA256)
	}
	if fbEv.SourceFile == "" || fbEv.SystemFunction == "" {
		t.Errorf("US-13 esperaba SourceFile y SystemFunction poblados: source=%q fn=%q", fbEv.SourceFile, fbEv.SystemFunction)
	}
	if fbEv.LineStart <= 0 || fbEv.LineEnd < fbEv.LineStart {
		t.Errorf("US-13 rango de líneas inválido: %d..%d", fbEv.LineStart, fbEv.LineEnd)
	}
	if fbEv.MotorPosition == nil || *fbEv.MotorPosition != 7741 ||
		fbEv.EncoderPosition == nil || *fbEv.EncoderPosition != 7727 ||
		fbEv.TargetPosition == nil || *fbEv.TargetPosition != 7742 {
		t.Errorf("US-13 posiciones de colimador faltantes en IncidentEventRef: M=%v E=%v T=%v",
			fbEv.MotorPosition, fbEv.EncoderPosition, fbEv.TargetPosition)
	}
	if !strings.HasPrefix(strings.TrimSpace(fbEv.RawBlock), "SR ") || !strings.Contains(fbEv.RawBlock, "EN ") {
		t.Errorf("US-13 RawBlock debe conservar bloque SR..EN completo, obtenido=%q", fbEv.RawBlock)
	}

	// 2. Verificar campos de reserva de imágenes en IncidentEventRef (US-07 -> US-13)
	if len(report.Cases.ReservaImagenes.Episodes) == 0 {
		t.Fatalf("US-13 esperaba episodios de Reserva de Imágenes")
	}
	imgEvents := report.Cases.ReservaImagenes.Episodes[0].Events
	hasBytes := false
	hasImages := false
	for _, ev := range imgEvents {
		if ev.RequestedBytes != nil && *ev.RequestedBytes == 344960000 {
			hasBytes = true
		}
		if ev.RequestedImages != nil && *ev.RequestedImages == 625 {
			hasImages = true
		}
	}
	if !hasBytes || !hasImages {
		t.Errorf("US-13 esperaba RequestedBytes y RequestedImages propagados en eventos de ReservaImagenes (bytes=%v images=%v)", hasBytes, hasImages)
	}

	// 3. Verificar contexto de estudio completado en US-09 -> US-13
	reportFP, err := AnalyzeCT99Diagnostics(sampleUS09US10Log, "gesys_ct99.log", thresholds)
	if err != nil {
		t.Fatalf("AnalyzeCT99Diagnostics(sampleUS09US10Log) error: %v", err)
	}
	if len(reportFP.Cases.ControlFalsosPositivos.CompletedStudies) == 0 {
		t.Fatalf("US-13 esperaba estudios completados en US-09")
	}
	stEv := reportFP.Cases.ControlFalsosPositivos.CompletedStudies[0].Event
	if stEv.ExamNumber != "34965" || stEv.Protocol != "7.6" || stEv.CompletedImages == nil || *stEv.CompletedImages != 98 {
		t.Errorf("US-13 datos de estudio faltantes en evento de estudio completado: exam=%q proto=%q imgs=%v",
			stEv.ExamNumber, stEv.Protocol, stEv.CompletedImages)
	}
}
