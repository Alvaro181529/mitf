package parser

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestUS01_US02_US03_GERevolutionEVO(t *testing.T) {
	sample := "A 1788458881\n" +
		"\r\rSR 404\n" +
		"1788452443\t0\t1\tThu Sep  3 16:20:43 2026\t260134640\t2\n" +
		"\ttgp\ttgp_subsys\n" +
		"gtcb_cmc_drv_req.cxx\t\t1115\n" +
		"\rThu Sep  3 16:20:43 2026 \n" +
		"Host : Table Sub-System    Ermes # : 260134640\n" +
		"Exception Class : Secondary    Severity : Pri/Soft\n" +
		"File : gtcb_cmc_drv_req.cxx    Line# : 1115\n" +
		"Function : No System Function Reported\n" +
		"Scan Type : None/Unknown Scan: 0/0/0\n" +
		"\n" +
		"Cradle clutch line forward 2 is disconnected.\n" +
		"\rEN 404\n" +
		"\r\rSR 510\n" +
		"1795704776\t0\t1\tFri Nov 27 14:52:56 2026\t260133189\t2\n" +
		"\ttgp\ttgp_subsys\n" +
		"collimator_ctrl.c\t\t412\n" +
		"\rFri Nov 27 14:52:56 2026 \n" +
		"Host : Table Gantry Processor    Ermes # : 260133189\n" +
		"Exception Class : Abort    Severity : Secondary\n" +
		"File : collimator_ctrl.c    Line# : 412\n" +
		"Function : Collimator Control\n" +
		"Scan Type : Helical Scan: 34865/1/1\n" +
		"\n" +
		"Filter B positioning fault: motor 7741 encoder 7727 target 7742.\n" +
		"\rEN 510\n" +
		"\r\rSR 165\n" +
		"1796296755\t0\t1\tThu Dec  3 11:19:15 2026\t210000441\t4\n" +
		"\tct99\tdms\n" +
		"CallbackHandlers.cxx\t\t247\n" +
		"\rImage space allocation failed. size 344960000 Error code: -1\n" +
		"\rEN 165\n" +
		"\r\rSR 218\n" +
		"1796296755\t1\t1\tThu Dec  3 11:19:15 2026\t200502003\t4\n" +
		"\tct99\tscanRx\n" +
		"srx_sma_manage_image_space.c\t\t1015\n" +
		"\rFunction: No system function reported\n" +
		"Cannot allocate image space for 625 images, allocated 0 images.\n" +
		"\rEN 218\n" +
		"\r\rSR 460\n" +
		"1794844450\t0\t1\tMon Nov 16 15:54:10 2026\t260100090\t2\n" +
		"\ttgp\ttgp_subsys\n" +
		"scIsrService.c\t\t165\n" +
		"\rMon Nov 16 15:54:10 2026 \n" +
		"Host : Table Gantry Processor    Ermes # : 260100090\n" +
		"Exception Class : Abort    Severity : Primary\n" +
		"File : scIsrService.c    Line# : 165\n" +
		"Function : SYSTEM MONITORING : HVDC Monitor\n" +
		"Scan Type : None/Unknown Scan: 0/0/0\n" +
		"\n" +
		"PDU KSS Contactor Status. Contactor Status: Open.\n" +
		"\rEN 460\n" +
		"\r\rSR 531\n" +
		"1788507668\t2\t1\tFri Sep  4 07:41:08 2026\t260142520\t7\n" +
		"\torp\torp_subsys\n" +
		"ThermalManager.cxx\t\t1428\n" +
		"\rFri Sep  4 07:41:06 2026 \n" +
		"Host : Das    Ermes # : 260142520\n" +
		"Exception Class : Secondary    Severity : Sec/Soft\n" +
		"File : ThermalManager.cxx    Line# : 1428\n" +
		"Function : No System Function Reported\n" +
		"Scan Type : None/Unknown Scan: 0/0/0\n" +
		"\n" +
		"Plenum 1 Temperature Out of Tolerance.\n" +
		"\rEN 531\n" +
		"\r\rSR 253\n" +
		"1796314767\t0\t1\tThu Dec  3 16:19:27 2026\t245279\t4\n" +
		"\tct99\tscanmgr\n" +
		"scanmgr_events.cxx\t\t2474\n" +
		"\r Function: System Control : Scan Control\n" +
		" Scan Type: Scout Scan: 34965/1/1\n" +
		" Scan Seq Id: 156000\n" +
		"Operator Aborted Scanning (via Gantry or Hard Key)\n" +
		"\rEN 253\n" +
		"\r\rSR 279\n" +
		"1796314800\t0\t1\tThu Dec  3 16:20:00 2026\t200109110\t4\n" +
		"\tct99\tscanRx\n" +
		"UIRx.cxx\t\t12136\n" +
		"\rFunction: Data Acquisition : OC Processing\n" +
		"End: Prospective Exam: 34965 : Protocol: 7.6\n" +
		"Series: 1 : Scans: 2 : Images: 2  (Scout)\n" +
		"Series: 2 : Scans: 1 : Images: 98 : PMRSeries(2)\n" +
		"\rEN 279\n"

	records, meta, counts, err := ParseCT99WithMeta(sample, "gesys_ct99.log", 0)
	if err != nil {
		t.Fatalf("ParseCT99WithMeta error: %v", err)
	}

	// --- US-01: Trazabilidad Forense ---
	if len(records) != 8 {
		t.Fatalf("Esperados 8 registros, obtenidos %d", len(records))
	}
	if meta.Filename != "gesys_ct99.log" || len(meta.FileSHA256) != 64 {
		t.Errorf("FileTraceMeta inválido: %+v", meta)
	}
	if meta.TotalRecords != 8 || meta.DistinctCodes != 8 {
		t.Errorf("Conteos meta esperados 8/8, obtenidos %d/%d", meta.TotalRecords, meta.DistinctCodes)
	}
	if meta.TimezoneStatus != "unconfirmed" {
		t.Errorf("TimezoneStatus esperado 'unconfirmed', obtenido %q", meta.TimezoneStatus)
	}

	// Validar posiciones exactas de archivo y bloque original íntegro
	for i, r := range records {
		if r.SourceFilename != "gesys_ct99.log" || r.FileSHA256 != meta.FileSHA256 {
			t.Errorf("Registro %d sin trazabilidad de archivo/SHA256", i)
		}
		if r.LineStart <= 0 || r.LineEnd < r.LineStart {
			t.Errorf("Registro %d líneas inválidas: %d..%d", i, r.LineStart, r.LineEnd)
		}
		if r.ByteOffset <= 0 || r.ByteLength <= 0 {
			t.Errorf("Registro %d byte offset/length inválidos: %d / %d", i, r.ByteOffset, r.ByteLength)
		}
		if !strings.HasPrefix(r.RawBlock, "SR ") || !strings.Contains(r.RawBlock, "EN ") {
			t.Errorf("Registro %d RawBlock incompleto: %q", i, r.RawBlock)
		}
		// Verificar que el offset apunta realmente a "SR " dentro del contenido original
		if int(r.ByteOffset)+3 > len(sample) || sample[r.ByteOffset:r.ByteOffset+3] != "SR " {
			t.Errorf("Registro %d ByteOffset %d no apunta a 'SR ', apunta a %q", i, r.ByteOffset, sample[r.ByteOffset:r.ByteOffset+3])
		}
	}

	// --- US-02: Contexto Clínico y Evidencia Técnica ---
	// 1. Embrague canal 2
	rClutch := records[0]
	if rClutch.Channel != "2" {
		t.Errorf("Embrague: esperado Channel='2', obtenido %q", rClutch.Channel)
	}
	if rClutch.ExceptionClass != "Secondary" || rClutch.OriginalSeverity != "Pri/Soft" {
		t.Errorf("Embrague: clase/severidad original inválida: %q / %q", rClutch.ExceptionClass, rClutch.OriginalSeverity)
	}

	// 2. Filtro B / Colimador (34865/1/1, motor 7741, encoder 7727, target 7742)
	rFilterB := records[1]
	if rFilterB.ExamSeriesScan != "34865/1/1" || rFilterB.ExamNumber != "34865" || rFilterB.SeriesNumber != "1" || rFilterB.ScanNumber != "1" {
		t.Errorf("Filtro B: ExamSeriesScan esperado '34865/1/1', obtenido %q", rFilterB.ExamSeriesScan)
	}
	if rFilterB.MotorPosition == nil || *rFilterB.MotorPosition != 7741 {
		t.Errorf("Filtro B: MotorPosition esperado 7741, obtenido %v", rFilterB.MotorPosition)
	}
	if rFilterB.EncoderPosition == nil || *rFilterB.EncoderPosition != 7727 {
		t.Errorf("Filtro B: EncoderPosition esperado 7727, obtenido %v", rFilterB.EncoderPosition)
	}
	if rFilterB.TargetPosition == nil || *rFilterB.TargetPosition != 7742 {
		t.Errorf("Filtro B: TargetPosition esperado 7742, obtenido %v", rFilterB.TargetPosition)
	}

	// 3. Reserva de imágenes (344960000 bytes, 625 imágenes, 0 asignadas)
	rBytes := records[2]
	if rBytes.RequestedBytes == nil || *rBytes.RequestedBytes != 344960000 {
		t.Errorf("Reserva bytes esperado 344960000, obtenido %v", rBytes.RequestedBytes)
	}
	rImgs := records[3]
	if rImgs.EventSeq != 1 {
		t.Errorf("EventSeq esperado 1, obtenido %d", rImgs.EventSeq)
	}
	if rImgs.RequestedImages == nil || *rImgs.RequestedImages != 625 || rImgs.AllocatedImages == nil || *rImgs.AllocatedImages != 0 {
		t.Errorf("Reserva imágenes esperado 625/0, obtenido %v/%v", rImgs.RequestedImages, rImgs.AllocatedImages)
	}

	// 4. PDU KSS Contactor (Critical, Abort/Primary)
	rKSS := records[4]
	if rKSS.ExceptionClass != "Abort" || rKSS.OriginalSeverity != "Primary" || rKSS.SystemFunction != "SYSTEM MONITORING : HVDC Monitor" {
		t.Errorf("KSS metadatos incorrectos: %+v", rKSS)
	}

	// 5. Plenum Sec/Soft (SeverityCode 7 soportado!)
	rPlenum := records[5]
	if rPlenum.SeverityCode != 7 || rPlenum.OriginalSeverity != "Sec/Soft" {
		t.Errorf("Plenum nivel 7 mal parseado: code=%d orig=%q", rPlenum.SeverityCode, rPlenum.OriginalSeverity)
	}

	// 6. STOP operador (245279)
	rOpStop := records[6]
	if rOpStop.ExamSeriesScan != "34965/1/1" || rOpStop.ScanSeqID != "156000" || rOpStop.ScanMode != "Scout" {
		t.Errorf("OpStop contexto clínico incorrecto: %+v", rOpStop)
	}

	// 7. Examen completado 34965 -> 98 imágenes helicoidales
	rCompleted := records[7]
	if rCompleted.ExamNumber != "34965" || rCompleted.Protocol != "7.6" || rCompleted.CompletedImages == nil || *rCompleted.CompletedImages != 98 {
		t.Errorf("Examen completado mal parseado: exam=%q proto=%q imgs=%v", rCompleted.ExamNumber, rCompleted.Protocol, rCompleted.CompletedImages)
	}

	// --- US-03: Discriminación en 4 Categorías de Alarma ---
	if rKSS.AlarmCategory != AlarmCategoryCritical || rKSS.AlarmCategoryLbl != "Crítica" {
		t.Errorf("KSS debe ser CRITICAL, obtenido %s (%s)", rKSS.AlarmCategory, rKSS.AlarmCategoryLbl)
	}
	if rFilterB.AlarmCategory != AlarmCategoryMajor || rBytes.AlarmCategory != AlarmCategoryMajor || rImgs.AlarmCategory != AlarmCategoryMajor {
		t.Errorf("Filtro B / Reserva deben ser MAJOR, obtenidos %s / %s / %s", rFilterB.AlarmCategory, rBytes.AlarmCategory, rImgs.AlarmCategory)
	}
	if rPlenum.AlarmCategory != AlarmCategoryMinor || rPlenum.AlarmCategoryLbl != "Menor" {
		t.Errorf("Plenum Sec/Soft debe ser MINOR, obtenido %s", rPlenum.AlarmCategory)
	}
	if rClutch.AlarmCategory != AlarmCategoryWarning || rOpStop.AlarmCategory != AlarmCategoryWarning {
		t.Errorf("Embrague y STOP operador deben ser WARNING, obtenidos %s / %s", rClutch.AlarmCategory, rOpStop.AlarmCategory)
	}
	if rCompleted.AlarmCategory != AlarmCategoryInfo || rCompleted.IsAlarm {
		t.Errorf("End Prospective Exam debe ser INFO (IsAlarm=false), obtenido %s (IsAlarm=%v)", rCompleted.AlarmCategory, rCompleted.IsAlarm)
	}

	// Verificar totales consolidados de las 4 categorías
	if counts.Critical != 1 || counts.Major != 3 || counts.Minor != 1 || counts.Warning != 2 || counts.Info != 1 || counts.TotalAlarms != 7 {
		t.Errorf("Conteos 4 categorías inesperados: %+v", counts)
	}

	// --- Filtros US-02 y US-03 ---
	req := httptest.NewRequest("GET", "/api/logs?alarm_category=MAJOR&exam=34865/1/1&code=260133189", nil)
	opts := ParseFilterOptions(req)
	filtered := ApplyFilters(records, opts)
	if len(filtered) != 1 || filtered[0].ErmesCode != "260133189" {
		t.Errorf("Filtro combinado MAJOR + exam + code falló: obtenidos %d", len(filtered))
	}

	onlyAlarms := ApplyFilters(records, FilterOptions{AlarmCategory: "ALARMS"})
	if len(onlyAlarms) != 7 {
		t.Errorf("Filtro ALARMS esperaba 7 registros, obtuvo %d", len(onlyAlarms))
	}
}

func TestParseRealLocalCT99LogIfPresent(t *testing.T) {
	const realPath = "/home/alvaro/Downloads/logsnuevo/log/gesys_ct99.log"
	rawBytes, err := os.ReadFile(realPath)
	if err != nil {
		t.Skip("Archivo local de referencia no presente en este entorno")
	}

	records, meta, counts, err := ParseCT99WithMeta(string(rawBytes), "gesys_ct99.log", 0)
	if err != nil {
		t.Fatalf("Error parseando log real: %v", err)
	}
	if len(records) != 11102 {
		t.Errorf("Esperados 11102 bloques en log local, obtenidos %d", len(records))
	}
	if meta.FileSHA256 != "2210c4653fe7be9f445ec14bcd5f4b1c003d3410c0cf7fd508cf9cce405891ee" {
		t.Errorf("SHA-256 inesperado: %s", meta.FileSHA256)
	}
	if counts.Critical == 0 || counts.Major == 0 || counts.Minor == 0 || counts.Warning == 0 {
		t.Errorf("Todas las 4 categorías deben tener presencia en el log real: %+v", counts)
	}
	t.Logf("Log real validado: records=%d distinct_codes=%d sha256=%s... | CRITICAL=%d MAJOR=%d MINOR=%d WARNING=%d INFO=%d",
		meta.TotalRecords, meta.DistinctCodes, meta.FileSHA256[:16],
		counts.Critical, counts.Major, counts.Minor, counts.Warning, counts.Info)
}
