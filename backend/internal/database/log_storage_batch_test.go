package database

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"mitfv2/internal/parser"
)

// TestBuildParsedLogsBatchQuery valida la construcción multi-fila por lotes para almacenamiento masivo
// en PostgreSQL (reducción de round-trips, límite de 65.535 parámetros y deduplicación intra-lote).
func TestBuildParsedLogsBatchQuery(t *testing.T) {
	const totalRecords = 11102
	records := make([]parser.GELogRecord, totalRecords)
	for i := 0; i < totalRecords; i++ {
		records[i] = parser.GELogRecord{
			SRID:             fmt.Sprintf("SR %d", i+1),
			Date:             "Thu Nov  5 09:56:29 2026",
			Timestamp:        "2026-11-05 09:56:29",
			Epoch:            1793872589 + int64(i),
			ErmesCode:        "260134640",
			SeverityCode:     2,
			Severity:         "Pri/Soft",
			Host:             "Table Gantry Processor",
			Process:          "tgp_subsys",
			SourceFile:       "scCradle.c:110",
			Message:          "Cradle clutch line forward 2 is disconnected.",
			SourceFilename:   "gesys_ct99.log",
			FileSHA256:       "2210c4653fe7be9f445ec14bcd5f4b1c003d3410c0cf7fd508cf9cce405891ee",
			LineStart:        i*10 + 1,
			LineEnd:          i*10 + 9,
			ByteOffset:       int64(i * 300),
			ExceptionClass:   "Secondary",
			OriginalSeverity: "Pri/Soft",
			AlarmCategory:    parser.AlarmCategoryWarning,
			ExamSeriesScan:   "34800/1/1",
			Channel:          "2",
		}
	}

	t0 := time.Now()
	batchCount := 0
	totalRows := 0
	for start := 0; start < len(records); start += ParsedLogsBatchSize {
		end := start + ParsedLogsBatchSize
		if end > len(records) {
			end = len(records)
		}
		q, args, rowCount := BuildParsedLogsBatchQuery(1, records[start:end])
		if rowCount == 0 || q == "" {
			t.Fatalf("Lote %d vacío inesperadamente", batchCount)
		}
		if len(args) > 65535 {
			t.Fatalf("Lote %d excede el límite de parámetros de PostgreSQL: %d", batchCount, len(args))
		}
		if len(args) != rowCount*32 {
			t.Fatalf("Lote %d desajuste argumentos vs columnas: args=%d rows=%d", batchCount, len(args), rowCount)
		}
		if !strings.Contains(q, "ON CONFLICT (server_id, sr_id, epoch) DO UPDATE") {
			t.Fatalf("Lote %d sin cláusula ON CONFLICT esperada", batchCount)
		}
		batchCount++
		totalRows += rowCount
	}
	dur := time.Since(t0)

	expectedBatches := (totalRecords + ParsedLogsBatchSize - 1) / ParsedLogsBatchSize
	if batchCount != expectedBatches {
		t.Errorf("Esperados %d lotes para %d registros, obtenidos %d", expectedBatches, totalRecords, batchCount)
	}
	if totalRows != totalRecords {
		t.Errorf("Esperadas %d filas efectivas, obtenidas %d", totalRecords, totalRows)
	}
	if dur > 500*time.Millisecond {
		t.Errorf("Construcción SQL batch excedió 500ms: %v", dur)
	}

	// Validar deduplicación intra-lote por (sr_id, epoch)
	dupBatch := []parser.GELogRecord{
		{SRID: "SR 10", Epoch: 1793872589, Message: "primera"},
		{SRID: "SR 10", Epoch: 1793872589, Message: "segunda-ultima"},
		{SRID: "SR 11", Epoch: 1793872590, Message: "otra"},
	}
	_, dupArgs, dupRows := BuildParsedLogsBatchQuery(1, dupBatch)
	if dupRows != 2 || len(dupArgs) != 64 {
		t.Fatalf("Deduplicación intra-lote esperaba 2 filas (64 args), obtuvo %d filas (%d args)", dupRows, len(dupArgs))
	}
	if dupArgs[20] != "segunda-ultima" {
		t.Errorf("Deduplicación debía conservar la última ocurrencia, obtuvo %v", dupArgs[20])
	}

	t.Logf("Batch SQL PASS | %d registros -> %d lotes (vs %d round-trips) | tiempo=%v",
		totalRecords, batchCount, totalRecords, dur)
}
