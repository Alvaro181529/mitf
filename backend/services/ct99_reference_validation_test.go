package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mitfv2/config"
	"mitfv2/internal/parser"
	"mitfv2/internal/sshclient"
)

// Hashes SHA-256 conocidos del archivo de referencia gesys_ct99.log.
const (
	// Perfil oficial GE Revolution EVO (Hoja de Comparación: 22.931 registros, 181 códigos)
	EVOOfficialReferenceSHA256 = "9fd9ef45174b4e5620619136ad1f3a0a81c07b09a7f40478a1a52fc5c4eee340"

	// Perfil del servidor CT99 configurado en backend/.env (11.102 registros, 138 códigos)
	ServerCT99ReferenceSHA256 = "2210c4653fe7be9f445ec14bcd5f4b1c003d3410c0cf7fd508cf9cce405891ee"
)

// loadRealCT99LogFromEnv carga backend/.env y obtiene gesys_ct99.log real desde CT99_REFERENCE_LOG_PATH
// o directamente vía SSH desde el servidor configurado (SSH_HOST / REMOTE_LOG_PATH).
func loadRealCT99LogFromEnv(tb testing.TB) (origin string, content string) {
	tb.Helper()

	if customPath := strings.TrimSpace(os.Getenv("CT99_REFERENCE_LOG_PATH")); customPath != "" {
		raw, err := os.ReadFile(customPath)
		if err != nil {
			tb.Fatalf("Error leyendo CT99_REFERENCE_LOG_PATH=%s: %v", customPath, err)
		}
		return "LOCAL:" + customPath, string(raw)
	}

	origWD, _ := os.Getwd()
	if _, err := os.Stat(filepath.Join("..", ".env")); err == nil {
		_ = os.Chdir("..")
		config.LoadConfig()
		_ = os.Chdir(origWD)
	} else {
		config.LoadConfig()
	}

	client := sshclient.NewSSHClient()
	target := client.GetTarget()
	if strings.TrimSpace(target.SSHHost) == "" {
		tb.Skip("SSH_HOST no configurado en backend/.env")
	}

	rawContent, err := client.ReadFullLogFile("gesys_ct99.log")
	if err != nil {
		tb.Skipf("Servidor SSH %s@%s:%d (%s) no alcanzable en este momento: %v",
			target.SSHUser, target.SSHHost, target.SSHPort, target.RemoteLogPath, err)
	}

	return "SSH:" + target.SSHHost + ":" + target.RemoteLogPath + "/gesys_ct99.log", rawContent
}

// TestCT99ReferenceLogValidation valida el archivo real gesys_ct99.log del servidor configurado en backend/.env:
//   - Integridad SHA-256 exacta y propagada a todos los registros
//   - Conteos exactos de registros brutos y códigos distintos sin deduplicación
//   - Trazabilidad de línea y desplazamiento de bytes en cada bloque SR..EN
//   - Detección y validación de los 5 casos diagnósticos (Embrague, Filtro B, Reserva Imágenes, PDU/JEDI y Falsos Positivos)
func TestCT99ReferenceLogValidation(t *testing.T) {
	origin, content := loadRealCT99LogFromEnv(t)

	actualSHA := parser.ComputeContentSHA256(content)
	if len(actualSHA) != 64 {
		t.Fatalf("SHA-256 inválido (%q) para %s", actualSHA, origin)
	}

	records, meta, alarmCounts, err := parser.ParseCT99WithMeta(content, "gesys_ct99.log", 0)
	if err != nil {
		t.Fatalf("Error parseando %s: %v", origin, err)
	}

	if meta.FileSHA256 != actualSHA {
		t.Fatalf("FileMeta.FileSHA256 (%s) difiere del hash calculado (%s)", meta.FileSHA256, actualSHA)
	}
	if meta.TimezoneStatus != "unconfirmed" {
		t.Errorf("TimezoneStatus esperado='unconfirmed', obtenido=%q", meta.TimezoneStatus)
	}

	// Verificar trazabilidad de línea y byte en todos los registros parseados
	for i := range records {
		r := &records[i]
		if r.FileSHA256 != actualSHA || r.SourceFilename != "gesys_ct99.log" {
			t.Fatalf("Registro #%d sin trazabilidad SHA-256/archivo", i)
		}
		if r.LineStart <= 0 || r.LineEnd < r.LineStart || r.ByteLength <= 0 {
			t.Fatalf("Registro #%d sin rango de líneas/bytes válido: L%d-%d off=%d len=%d",
				i, r.LineStart, r.LineEnd, r.ByteOffset, r.ByteLength)
		}
		if int(r.ByteOffset)+3 > len(content) || content[r.ByteOffset:r.ByteOffset+3] != "SR " {
			t.Fatalf("Registro #%d ByteOffset=%d no apunta a 'SR '", i, r.ByteOffset)
		}
	}

	report := AnalyzeCT99DiagnosticsFromRecords(records, meta, alarmCounts, DefaultCTDiagnosticThresholds())
	if report.RawCountsSummary.Deduplicated {
		t.Errorf("El conteo bruto nunca debe deduplicarse")
	}
	if report.RawCountsSummary.TotalRawRecords != len(records) {
		t.Errorf("Desajuste TotalRawRecords=%d vs len(records)=%d", report.RawCountsSummary.TotalRawRecords, len(records))
	}

	switch actualSHA {
	case EVOOfficialReferenceSHA256:
		if report.RawCountsSummary.TotalRawRecords != 22931 || report.RawCountsSummary.DistinctCodes != 181 {
			t.Fatalf("[EVO Oficial] esperados 22931 registros / 181 códigos, obtenidos %d / %d",
				report.RawCountsSummary.TotalRawRecords, report.RawCountsSummary.DistinctCodes)
		}
		// Caso 1 — Mesa / Embrague
		c1 := report.Cases.MesaEmbrague
		if !c1.Detected || !c1.Recurrent || c1.Code260134640Count != 6081 || c1.Code260134642Count != 4993 || c1.TotalClutchWarnings != 11074 {
			t.Errorf("[EVO Oficial] Caso 1 esperado 6081+4993=11074, obtenido %d+%d=%d",
				c1.Code260134640Count, c1.Code260134642Count, c1.TotalClutchWarnings)
		}
		if len(c1.ChannelsDetected) == 0 || c1.ChannelsDetected[0] != "2" {
			t.Errorf("[EVO Oficial] Caso 1 esperaba canal 2, obtenido %v", c1.ChannelsDetected)
		}
		// Caso 2 — Filtro B / Aborto
		c2 := report.Cases.FiltroBAborto
		if !c2.Detected || c2.TotalEpisodes == 0 {
			t.Fatalf("[EVO Oficial] Caso 2 (Filtro B) no detectado")
		}
		found34865 := false
		for _, ep := range c2.Episodes {
			if ep.ExamSeriesScan == "34865/1/1" {
				found34865 = true
				if !ep.SameSecondTie {
					t.Errorf("[EVO Oficial] Caso 2 esperaba SameSecondTie=true en 34865/1/1")
				}
				if ep.MotorPosition == nil || *ep.MotorPosition != 7741 ||
					ep.EncoderPosition == nil || *ep.EncoderPosition != 7727 ||
					ep.TargetPosition == nil || *ep.TargetPosition != 7742 {
					t.Errorf("[EVO Oficial] Caso 2 posiciones inesperadas: mot=%v enc=%v tgt=%v",
						ep.MotorPosition, ep.EncoderPosition, ep.TargetPosition)
				}
			}
		}
		if !found34865 {
			t.Errorf("[EVO Oficial] Caso 2 no encontró el escaneo 34865/1/1")
		}
		// Caso 3 — Reserva de imágenes
		c3 := report.Cases.ReservaImagenes
		if !c3.Detected || c3.MaxRequestedBytes < 344960000 || c3.MaxRequestedImages < 625 {
			t.Errorf("[EVO Oficial] Caso 3 métricas inesperadas: detected=%v maxBytes=%d maxImgs=%d",
				c3.Detected, c3.MaxRequestedBytes, c3.MaxRequestedImages)
		}
		// Caso 4 — Cascada PDU / JEDI
		c4 := report.Cases.PDUJedi
		if !c4.Detected || c4.TotalEpisodes == 0 || !c4.Episodes[0].CompleteCascade {
			t.Errorf("[EVO Oficial] Caso 4 esperaba cascada completa 5/5")
		}
		// Caso 5 — Control de falsos positivos
		c5 := report.Cases.ControlFalsosPositivos
		if !c5.Detected || c5.CorrelatedOperatorStopsCount == 0 || !c5.BothFactsPreserved {
			t.Errorf("[EVO Oficial] Caso 5 incompleto: stops=%d corr=%d both=%v",
				c5.OperatorStopEpisodesCount, c5.CorrelatedOperatorStopsCount, c5.BothFactsPreserved)
		}

	case ServerCT99ReferenceSHA256:
		if report.RawCountsSummary.TotalRawRecords != 11102 || report.RawCountsSummary.DistinctCodes != 138 {
			t.Fatalf("[Servidor CT99] esperados 11102 registros / 138 códigos, obtenidos %d / %d",
				report.RawCountsSummary.TotalRawRecords, report.RawCountsSummary.DistinctCodes)
		}
		// Caso 1 — Mesa / Embrague
		c1 := report.Cases.MesaEmbrague
		if !c1.Detected || !c1.Recurrent || c1.Code260134640Count != 3399 || c1.Code260134642Count != 3312 || c1.TotalClutchWarnings != 6711 {
			t.Errorf("[Servidor CT99] Caso 1 esperado 3399+3312=6711, obtenido %d+%d=%d",
				c1.Code260134640Count, c1.Code260134642Count, c1.TotalClutchWarnings)
		}
		if len(c1.ChannelsDetected) == 0 || c1.ChannelsDetected[0] != "2" {
			t.Errorf("[Servidor CT99] Caso 1 esperaba canal 2, obtenido %v", c1.ChannelsDetected)
		}
		// Caso 3 — Reserva de imágenes
		if !report.Cases.ReservaImagenes.Detected || report.Cases.ReservaImagenes.TotalEpisodes == 0 {
			t.Errorf("[Servidor CT99] Caso 3 (Reserva de imágenes) no detectado")
		}
		// Caso 4 — Cascada PDU / JEDI
		if !report.Cases.PDUJedi.Detected || report.Cases.PDUJedi.TotalEpisodes != 1 || !report.Cases.PDUJedi.Episodes[0].CompleteCascade {
			t.Errorf("[Servidor CT99] Caso 4 esperaba 1 episodio completo 5/5")
		}
		// Caso 5 — Control de falsos positivos
		c5 := report.Cases.ControlFalsosPositivos
		if !c5.Detected || c5.OperatorStopEpisodesCount != 177 || c5.CorrelatedOperatorStopsCount != 170 ||
			c5.CompletedStudiesCount != 208 || c5.CompletedImagesTotal != 19738 || !c5.BothFactsPreserved {
			t.Errorf("[Servidor CT99] Caso 5 inesperado: stops=%d/%d studies=%d imgs=%d both=%v",
				c5.OperatorStopEpisodesCount, c5.CorrelatedOperatorStopsCount,
				c5.CompletedStudiesCount, c5.CompletedImagesTotal, c5.BothFactsPreserved)
		}

	default:
		if report.RawCountsSummary.TotalRawRecords == 0 || report.RawCountsSummary.DistinctCodes == 0 {
			t.Fatalf("El archivo %s no produjo registros válidos", origin)
		}
	}

	t.Logf("[%s] VALIDADO | SHA-256=%s | Raw=%d | Códigos=%d | Categorías(C=%d M=%d m=%d W=%d I=%d) | Caso1(Embrague)=%d | Caso2(FiltroB)=%d ep | Caso3(ReservaImg)=%d ep | Caso4(PDU/JEDI)=%d ep | Caso5(STOP=%d ep, EstudiosOK=%d, BothFacts=%v)",
		origin,
		actualSHA,
		report.RawCountsSummary.TotalRawRecords,
		report.RawCountsSummary.DistinctCodes,
		alarmCounts.Critical, alarmCounts.Major, alarmCounts.Minor, alarmCounts.Warning, alarmCounts.Info,
		report.Cases.MesaEmbrague.TotalClutchWarnings,
		report.Cases.FiltroBAborto.TotalEpisodes,
		report.Cases.ReservaImagenes.TotalEpisodes,
		report.Cases.PDUJedi.TotalEpisodes,
		report.Cases.ControlFalsosPositivos.OperatorStopEpisodesCount,
		report.Cases.ControlFalsosPositivos.CompletedStudiesCount,
		report.Cases.ControlFalsosPositivos.BothFactsPreserved,
	)
}
