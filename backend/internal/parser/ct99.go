package parser

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// GELogRecord representa un registro individual extraído del archivo de logs gesys_ct99.log (o gesys_lx-mr.log).
type GELogRecord struct {
	SRID              string `json:"sr_id"`                   // Identificador del bloque: "SR 409"
	Date              string `json:"date"`                    // Fecha original: "Thu Sep 3 16:19:13 2026"
	Timestamp         string `json:"timestamp"`               // Fecha estándar: "2026-09-03 16:19:13"
	TimestampISO      string `json:"timestamp_iso"`           // Formato ISO-8601 UTC: "2026-09-03T16:19:13Z"
	Epoch             int64  `json:"epoch"`                   // Timestamp en formato Unix Epoch
	TimestampRaw      string `json:"timestamp_raw,omitempty"` // Texto original sin alteración: "Mon Sep 14 17:11:27 2026"
	EventSeq          int    `json:"event_seq"`               // Secuencia intra-segundo (col 2 del encabezado)
	TimezoneStatus    string `json:"timezone_status,omitempty"`
	ErmesCode         string `json:"ermes_code"`
	SeverityCode      int    `json:"severity_code"`
	Severity          string `json:"severity"`                    // Clase/severidad legible: "Info", "Pri/Soft", "Pri/Hard", "Fatal", "Primary", etc.
	ExceptionClass    string `json:"exception_class,omitempty"`   // Clase GE original en cuerpo: "Abort", "Safe State", "Secondary"
	OriginalSeverity  string `json:"original_severity,omitempty"` // Severidad GE original en cuerpo: "Primary", "Secondary", "Pri/Soft", "Sec/Soft"
	SystemFunction    string `json:"system_function,omitempty"`   // Función del subsistema reportada en cuerpo
	AlarmCategory     string `json:"alarm_category,omitempty"`    // US-03: "CRITICAL", "MAJOR", "MINOR", "WARNING", "INFO"
	AlarmCategoryLbl  string `json:"alarm_category_label,omitempty"`
	IsAlarm           bool   `json:"is_alarm"`
	AlarmRuleReason   string `json:"alarm_rule_reason,omitempty"`
	Host              string `json:"host"`
	Process           string `json:"process,omitempty"`
	SourceFile        string `json:"source_file,omitempty"`
	Device            string `json:"device,omitempty"`
	SerialNumber      string `json:"serial_number,omitempty"`
	TubeHealthIndex   string `json:"tube_health_index,omitempty"`
	TubeHeatLoad      string `json:"tube_heat_load,omitempty"`
	AccumulatedScans  string `json:"accumulated_scans,omitempty"`
	TotalSliceCount   string `json:"total_slice_count,omitempty"`
	MasAccumulated    string `json:"mas_accumulated,omitempty"`
	GantryRevolutions string `json:"gantry_revolutions,omitempty"`
	TubeTemperature   string `json:"tube_temperature,omitempty"`
	Message           string `json:"message"`

	// Trazabilidad forense al archivo fuente (US-01)
	SourceFilename string `json:"source_filename,omitempty"` // Nombre del archivo origen (ej: "gesys_ct99.log")
	FileSHA256     string `json:"file_sha256,omitempty"`     // SHA-256 hexadecimal del archivo fuente
	LineStart      int    `json:"line_start,omitempty"`      // Línea inicial 1-indexed del bloque SR..EN
	LineEnd        int    `json:"line_end,omitempty"`        // Línea final 1-indexed del bloque SR..EN
	ByteOffset     int64  `json:"byte_offset"`               // Desplazamiento exacto en bytes del bloque
	ByteLength     int    `json:"byte_length,omitempty"`     // Longitud en bytes del bloque original
	RawBlock       string `json:"raw_block,omitempty"`       // Bloque íntegro original SR..EN sin truncar

	// Contexto clínico y evidencia técnica extraída (US-02)
	ScanType        string `json:"scan_type,omitempty"`        // Ej: "Scout Scan", "Helical Scan", "Axial Scan"
	ScanMode        string `json:"scan_mode,omitempty"`        // Ej: "Scout", "Helical", "Axial"
	ExamNumber      string `json:"exam_number,omitempty"`      // Ej: "34865", "34965", "34966"
	SeriesNumber    string `json:"series_number,omitempty"`    // Ej: "1", "2"
	ScanNumber      string `json:"scan_number,omitempty"`      // Ej: "1", "2"
	ExamSeriesScan  string `json:"exam_series_scan,omitempty"` // Ej: "34865/1/1"
	ScanSeqID       string `json:"scan_seq_id,omitempty"`      // Ej: "156000"
	Protocol        string `json:"protocol,omitempty"`         // Ej: "7.6"
	Channel         string `json:"channel,omitempty"`          // Ej: "2" (embrague/canal)
	MotorPosition   *int   `json:"motor_position,omitempty"`   // Ej: 7741 (colimador / filtro B)
	EncoderPosition *int   `json:"encoder_position,omitempty"` // Ej: 7727 (colimador / filtro B)
	TargetPosition  *int   `json:"target_position,omitempty"`  // Ej: 7742 (posición objetivo)
	RequestedBytes  *int64 `json:"requested_bytes,omitempty"`  // Ej: 344960000 (reserva de imágenes)
	RequestedImages *int   `json:"requested_images,omitempty"` // Ej: 625 (imágenes solicitadas)
	AllocatedImages *int   `json:"allocated_images,omitempty"` // Ej: 0 (imágenes asignadas)
	CompletedImages *int   `json:"completed_images,omitempty"` // Ej: 98, 32, 71 (imágenes completadas)

	// Campos enriquecidos para Resonancia Magnética (MRI)
	ModalityTag      string `json:"modality_tag,omitempty"`
	MRICategory      string `json:"mri_category,omitempty"`
	MulticoilChannel string `json:"multicoil_channel,omitempty"`
	MulticoilCurrent string `json:"multicoil_current,omitempty"`
	MulticoilMask    string `json:"multicoil_mask,omitempty"`
	PrescanStatus    string `json:"prescan_status,omitempty"`
	SuccessfulScans  *int   `json:"successful_scans,omitempty"`
	FailedScans      *int   `json:"failed_scans,omitempty"`
}

// MRILogStats resume los eventos críticos detectados en gesys_lx-mr.log.
type MRILogStats struct {
	TotalRecords         int    `json:"total_records"`
	CriticalCount        int    `json:"critical_count"`
	WarningCount         int    `json:"warning_count"`
	InfoCount            int    `json:"info_count"`
	MulticoilFaultsCount int    `json:"multicoil_faults_count"`
	PrescanFailuresCount int    `json:"prescan_failures_count"`
	TableInterlocksCount int    `json:"table_interlocks_count"`
	ScanCounterEvents    int    `json:"scan_counter_events"`
	TotalSuccessfulScans int    `json:"total_successful_scans"`
	TotalFailedScans     int    `json:"total_failed_scans"`
	LastSoftwareVersion  string `json:"last_software_version,omitempty"`
}

// Expresiones regulares precompiladas para optimizar el rendimiento sin recompilación
var (
	reBlockHeader = regexp.MustCompile(`^SR\s+(\d+)`)
	reBlockFooter = regexp.MustCompile(`^EN\s+(\d+)`)

	// Regex de extracción clave-valor en cuerpo
	reErmesHash         = regexp.MustCompile(`(?i)Ermes\s*#\s*:\s*(\w+)`)
	reExceptionClassSev = regexp.MustCompile(`(?i)Exception\s+Class\s*:\s*(.+?)\s+Severity\s*:\s*(.+)`)
	reSystemFunction    = regexp.MustCompile(`(?i)^Function\s*:\s*(.+)`)
	reScanSeqID         = regexp.MustCompile(`(?i)^Scan\s+Seq\s+Id\s*:\s*(\S+)`)
	reDevice            = regexp.MustCompile(`(?i)Device\s*:\s*(.+)`)
	reSerialNumber      = regexp.MustCompile(`(?i)Serial\s+Number\s*:\s*(.+)`)
	reTubeHealthIndex   = regexp.MustCompile(`(?i)Tube\s+Health\s+Index\s*:\s*([\d\.]+\s*%?)`)
	reTubeHeatLoad      = regexp.MustCompile(`(?i)Tube\s+Heat\s+Load\s*:\s*([\d\.]+\s*%?)`)
	reScans             = regexp.MustCompile(`(?i)Accumulated\s+Scans\s*:\s*(\d+)`)
	reSlices            = regexp.MustCompile(`(?i)Total\s+Slice\s+Count\s*:\s*(\d+)`)
	reMasAccumulated    = regexp.MustCompile(`(?i)(?:reports\s+a\s+total\s+of\s+([\d\.]+)\s*ma\*?s|mAs\s*(?:Accumulated)?\s*:\s*([\d\.]+))`)
	reGantryRevolutions = regexp.MustCompile(`(?i)Total\s+No\.\s+of\s+Gantry\s+Revolutions\s*:\s*(\d+)`)
	reTubeTemp          = regexp.MustCompile(`(?i)Tube\s+temperature\s+.*?([\d\.]+)\s*degrees\s+Celsius`)

	// Regex US-02: Extracción de contexto clínico (Exam/Series/Scan, Canal, Colimador, Reserva, Imágenes)
	reScanTypeTriple  = regexp.MustCompile(`(?i)^Scan\s+Type\s*:\s*([^:]+?)\s*:\s*(\d+)\s*/\s*(\d+)\s*/\s*(\d+)`)
	reExamSeriesKV    = regexp.MustCompile(`(?i)\bexam\s*=\s*(\d+)\s*,\s*series\s*=\s*(\d+)(?:\s*,\s*(?:seqnum|scan)\s*=\s*(\d+))?`)
	reNumSlicesKV     = regexp.MustCompile(`(?i)\bnumslices\s*=\s*(\d+)`)
	reProspectiveExam = regexp.MustCompile(`(?i)(?:End:\s*)?(?:Prospective|Retrospective)\s+Exam\s*:\s*(\d+)(?:\s*:\s*Protocol\s*:\s*([^\r\n:]+))?`)
	reSeriesImages    = regexp.MustCompile(`(?i)Series\s*:\s*(\d+)\s*:\s*(?:Scans\s*:\s*(\d+)\s*:\s*)?Images\s*:\s*(\d+)`)
	reGenericTriple   = regexp.MustCompile(`(?i)(?:scan|exam|study)\s*[:#]?\s*(\d{4,7})/(\d+)/(\d+)`)
	reClutchChannel   = regexp.MustCompile(`(?i)clutch\s+line\s+(?:forward|reverse)\s+(\d+)`)
	reGenericChannel  = regexp.MustCompile(`(?i)\b(?:channel|canal|ch)\s*[:#]?\s*(\d+)\b`)
	reMotorPos        = regexp.MustCompile(`(?i)\bmotor(?:\s+pos(?:ition)?)?\s*[:=]?\s*(-?\d+)`)
	reEncoderPos      = regexp.MustCompile(`(?i)\bencoder(?:\s+pos(?:ition)?)?\s*[:=]?\s*(-?\d+)`)
	reTargetPos       = regexp.MustCompile(`(?i)\b(?:target|commanded|cmd|desired|goal|objetivo)(?:\s+pos(?:ition)?)?\s*[:=]?\s*(-?\d+)`)
	reAllocBytes      = regexp.MustCompile(`(?i)image\s+space\s+allocation\s+failed[^\d]*size\s*[:=]?\s*(\d+)`)
	reAllocImages     = regexp.MustCompile(`(?i)allocate\s+image\s+space\s+for\s+(\d+)\s+images?,\s*allocated\s+(\d+)\s+images?`)
	reHelicalImages   = regexp.MustCompile(`(?i)(\d+)\s+(?:helical\s+)?images?\s+(?:completed|reconstructed|acquired)`)

	// Regex MRI
	reMRMulticoilChannel = regexp.MustCompile(`(?i)(MCD\d+\s+Channel\s+\d+\s+of\s+\d+)`)
	reMRMulticoilVal     = regexp.MustCompile(`(?i)Value:\s*([\d\.]+\s*mA)\s+Limit:\s*([\d\.]+\s*mA)`)
	reMRFailedMask       = regexp.MustCompile(`(?i)Mask\s+of\s+failed\s+channels:\s*(0x[0-9a-fA-F]+)`)
	reMRScanCounters     = regexp.MustCompile(`(?i)No\s+of\s+Successful\s+Scan\s*=\s*(\d+)\s*,\s*No\s+of\s+Failed\s+Scan\s*=\s*(\d+)`)
	reMRSystemUpSW       = regexp.MustCompile(`(?i)System\s+Up\.\s+sw=([^\s]+)`)

	// Regex para detectar fechas estándar (ej: "Mon Sep 14 17:11:27 2026" o "Thu Sep  3 16:25:00 2026")
	reDate = regexp.MustCompile(`(?:Mon|Tue|Wed|Thu|Fri|Sat|Sun)\s+(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+\d+\s+\d{2}:\d{2}:\d{2}\s+\d{4}`)
)

// MapSeverity traduce el código numérico a su etiqueta textual en estándar GE Healthcare.
func MapSeverity(code int) string {
	switch code {
	case 1:
		return "Info"
	case 2:
		return "Pri/Soft"
	case 3:
		return "Pri/Hard"
	case 4:
		return "Fatal"
	case 6:
		return "System/Usage"
	case 7:
		return "Sec/Soft"
	default:
		return "Unknown"
	}
}

// ParseAndFormatTimestamp analiza y formatea fechas tipo "Thu Sep  3 16:25:00 2026" o "Mon Sep 14 17:11:27 2026"
func ParseAndFormatTimestamp(raw string, existingEpoch int64) (string, string, string, int64) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		if existingEpoch > 0 {
			t := time.Unix(existingEpoch, 0).UTC()
			return t.Format("2006-01-02 15:04:05"), t.Format(time.RFC3339), t.Format(time.ANSIC), existingEpoch
		}
		return "", "", "", 0
	}

	formats := []string{
		time.ANSIC,
		"Mon Jan _2 15:04:05 2006",
		"Mon Jan 02 15:04:05 2006",
		"2006-01-02 15:04:05",
		time.RFC3339,
	}

	var parsedTime time.Time
	var err error
	for _, f := range formats {
		parsedTime, err = time.Parse(f, raw)
		if err == nil {
			break
		}
	}

	if err == nil {
		formatted := parsedTime.Format("2006-01-02 15:04:05")
		iso := parsedTime.Format(time.RFC3339)
		epoch := existingEpoch
		if epoch <= 0 {
			epoch = parsedTime.Unix()
		}
		return formatted, iso, raw, epoch
	}

	if existingEpoch > 0 {
		t := time.Unix(existingEpoch, 0).UTC()
		formatted := t.Format("2006-01-02 15:04:05")
		iso := t.Format(time.RFC3339)
		return formatted, iso, raw, existingEpoch
	}

	return raw, "", raw, existingEpoch
}

// containsFoldASCII verifica rápidamente si s contiene substr (substr debe estar en minúsculas) sin asignar strings nuevos.
func containsFoldASCII(s, lowerSubstr string) bool {
	n := len(lowerSubstr)
	if n == 0 {
		return true
	}
	if len(s) < n {
		return false
	}
	first := lowerSubstr[0]
	limit := len(s) - n
	for i := 0; i <= limit; i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != first {
			continue
		}
		match := true
		for j := 1; j < n; j++ {
			cj := s[i+j]
			if cj >= 'A' && cj <= 'Z' {
				cj += 'a' - 'A'
			}
			if cj != lowerSubstr[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// parseBlockMarker extrae el ID numérico de líneas "SR <num>" o "EN <num>" sin usar regex (fast-path US-16).
func parseBlockMarker(trimmed, prefix string) (string, bool) {
	if !strings.HasPrefix(trimmed, prefix) {
		return "", false
	}
	rest := strings.TrimSpace(trimmed[len(prefix):])
	if len(rest) == 0 {
		return "", false
	}
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return "", false
	}
	return rest[:end], true
}

// ParseCT99Logs lee un reader línea por línea mediante bufio.Reader para conservar
// con exactitud el número de línea y el desplazamiento en bytes (US-01) de cada bloque SR..EN.
func ParseCT99Logs(r io.Reader, maxRecords int) ([]GELogRecord, error) {
	reader := bufio.NewReaderSize(r, 128*1024)

	initCap := 256
	if maxRecords > 0 && maxRecords < initCap {
		initCap = maxRecords
	}
	records := make([]GELogRecord, 0, initCap)
	var currentID string
	var inBlock bool
	blockLines := make([]string, 0, 16)
	var rawBlockBuilder strings.Builder
	rawBlockBuilder.Grow(512)

	var lineNum int
	var currentByteOffset int64
	var blockStartLine int
	var blockStartByte int64

	for {
		rawLine, err := reader.ReadString('\n')
		if len(rawLine) > 0 {
			lineNum++
			lineByteLen := int64(len(rawLine))
			cleanLine := strings.TrimRight(rawLine, "\r\n")
			trimmed := strings.TrimSpace(cleanLine)

			if !inBlock {
				if id, ok := parseBlockMarker(trimmed, "SR"); ok && len(trimmed) > 2 && (trimmed[2] == ' ' || trimmed[2] == '\t') {
					inBlock = true
					currentID = id
					blockStartLine = lineNum
					srIdx := strings.Index(rawLine, "SR ")
					if srIdx < 0 {
						srIdx = strings.Index(rawLine, "SR")
						if srIdx < 0 {
							srIdx = 0
						}
					}
					blockStartByte = currentByteOffset + int64(srIdx)
					blockLines = append(blockLines[:0], cleanLine)
					rawBlockBuilder.Reset()
					rawBlockBuilder.WriteString(rawLine[srIdx:])
				}
			} else {
				blockLines = append(blockLines, cleanLine)
				rawBlockBuilder.WriteString(rawLine)

				if footerID, ok := parseBlockMarker(trimmed, "EN"); ok && len(trimmed) > 2 && (trimmed[2] == ' ' || trimmed[2] == '\t') {
					if footerID == currentID {
						record := parseSingleBlock(currentID, blockLines)
						record.LineStart = blockStartLine
						record.LineEnd = lineNum
						record.ByteOffset = blockStartByte
						record.ByteLength = int((currentByteOffset + lineByteLen) - blockStartByte)
						record.RawBlock = strings.TrimSpace(rawBlockBuilder.String())
						records = append(records, record)

						if maxRecords > 0 && len(records) >= maxRecords {
							break
						}
					}
					inBlock = false
					currentID = ""
					blockLines = blockLines[:0]
					rawBlockBuilder.Reset()
				}
			}

			currentByteOffset += lineByteLen
		}

		if err != nil {
			if err == io.EOF {
				break
			}
			return records, fmt.Errorf("error escaneando archivo de log: %w", err)
		}
	}

	return records, nil
}

// ParseCT99String procesa un texto string directamente.
func ParseCT99String(content string, maxRecords int) ([]GELogRecord, error) {
	return ParseCT99Logs(strings.NewReader(content), maxRecords)
}

// ParseCT99WithMeta procesa un contenido completo y enriquece cada registro con el nombre de archivo
// y SHA-256 (US-01), devolviendo además el resumen forense y los conteos de las 4 categorías (US-03).
func ParseCT99WithMeta(content string, filename string, maxRecords int) ([]GELogRecord, FileTraceMeta, AlarmCategoryCounts, error) {
	records, err := ParseCT99String(content, maxRecords)
	if err != nil {
		return nil, FileTraceMeta{}, AlarmCategoryCounts{}, err
	}

	fileMeta := BuildFileTraceMeta(content, filename, records)
	for i := range records {
		records[i].SourceFilename = filename
		records[i].FileSHA256 = fileMeta.FileSHA256
	}

	alarmCounts := ComputeAlarmCategoryCounts(records)
	return records, fileMeta, alarmCounts, nil
}

// parseSingleBlock analiza el contenido de un bloque individual delimitado por SR/EN.
func parseSingleBlock(srID string, lines []string) GELogRecord {
	formattedSRID := srID
	if !strings.HasPrefix(srID, "SR ") {
		formattedSRID = "SR " + srID
	}

	rec := GELogRecord{
		SRID:           formattedSRID,
		TimezoneStatus: "unconfirmed",
	}

	var contentLines []string
	var nonMetaLines []string
	var rawDateFound string

	innerLines := lines
	if len(lines) > 2 {
		innerLines = lines[1 : len(lines)-1]
	}

	for i := 0; i < len(innerLines); i++ {
		rawLine := innerLines[i]
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		contentLines = append(contentLines, trimmed)
	}

	if len(contentLines) >= 3 {
		fields0 := strings.Split(contentLines[0], "\t")
		if len(fields0) < 5 {
			fields0 = strings.Fields(contentLines[0])
		}

		if len(fields0) >= 1 {
			if ep, err := strconv.ParseInt(strings.TrimSpace(fields0[0]), 10, 64); err == nil {
				rec.Epoch = ep
			}
		}
		if len(fields0) >= 2 {
			if seq, err := strconv.Atoi(strings.TrimSpace(fields0[1])); err == nil {
				rec.EventSeq = seq
			}
		}

		for j := len(fields0) - 1; j >= 0; j-- {
			val := strings.TrimSpace(fields0[j])
			if rec.SeverityCode == 0 {
				if sCode, err := strconv.Atoi(val); err == nil && sCode >= 1 && sCode <= 7 {
					rec.SeverityCode = sCode
					rec.Severity = MapSeverity(sCode)
					continue
				}
			}
			if rec.ErmesCode == "" {
				if len(val) >= 4 || val == "0" {
					rec.ErmesCode = val
				}
			}
		}

		if d := reDate.FindString(contentLines[0]); d != "" {
			rawDateFound = d
		}

		fields1 := strings.Split(contentLines[1], "\t")
		if len(fields1) >= 2 {
			rec.Process = strings.TrimSpace(fields1[len(fields1)-1])
			rec.Host = strings.TrimSpace(fields1[0])
		} else {
			fields1 = strings.Fields(contentLines[1])
			if len(fields1) >= 2 {
				rec.Process = strings.TrimSpace(fields1[len(fields1)-1])
				rec.Host = strings.TrimSpace(fields1[0])
			} else if len(fields1) == 1 {
				rec.Process = fields1[0]
				rec.Host = fields1[0]
			}
		}

		rec.SourceFile = strings.Join(strings.Fields(contentLines[2]), ":")

		innerLines = innerLines[3:]
	}

	var nonScoutImagesTotal int
	var scoutImagesTotal int
	var hasNonScoutSeriesImages bool

	for _, rawLine := range innerLines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if strings.Contains(line, ":") && len(line) >= 20 {
			if d := reDate.FindString(line); d != "" {
				if rawDateFound == "" || strings.TrimSpace(line) == strings.TrimSpace(d) {
					rawDateFound = d
				}
				if strings.TrimSpace(line) == strings.TrimSpace(d) {
					continue
				}
			}
		}

		if strings.Contains(line, "Ermes # :") || strings.Contains(line, "Host :") {
			if rec.ErmesCode == "" {
				if m := reErmesHash.FindStringSubmatch(line); len(m) > 1 {
					rec.ErmesCode = strings.TrimSpace(m[1])
				}
			}
			if strings.Contains(line, "Host :") {
				parts := strings.Split(line, "Host :")
				if len(parts) > 1 {
					sub := strings.Split(parts[1], "Ermes")[0]
					if s := strings.TrimSpace(sub); s != "" {
						rec.Host = s
					}
				}
			}
			continue
		}

		// US-01 / US-03: Extraer Exception Class y Severity originales de GE
		if containsFoldASCII(line, "exception class") {
			if m := reExceptionClassSev.FindStringSubmatch(line); len(m) > 2 {
				rec.ExceptionClass = strings.TrimSpace(m[1])
				rec.OriginalSeverity = strings.TrimSpace(m[2])
				if rec.OriginalSeverity != "" {
					rec.Severity = rec.OriginalSeverity
				}
				continue
			}
		}

		// Ignorar línea redundante "File : xxx    Line# : yyy" solo si ya tenemos SourceFile
		if strings.HasPrefix(line, "File :") && strings.Contains(line, "Line# :") {
			continue
		}

		if containsFoldASCII(line, "function") {
			if m := reSystemFunction.FindStringSubmatch(line); len(m) > 1 {
				fn := strings.TrimSpace(m[1])
				if fn != "" && !strings.EqualFold(fn, "No System Function Reported") {
					rec.SystemFunction = fn
				}
				continue
			}
		}

		if containsFoldASCII(line, "scan seq id") {
			if m := reScanSeqID.FindStringSubmatch(line); len(m) > 1 {
				rec.ScanSeqID = strings.TrimSpace(m[1])
				continue
			}
		}

		// US-02: Extraer Scan Type y Exam/Series/Scan (ej: "Scan Type : Helical Scan: 34865/1/1")
		if containsFoldASCII(line, "scan type") {
			if m := reScanTypeTriple.FindStringSubmatch(line); len(m) > 4 {
				st := strings.TrimSpace(m[1])
				rec.ScanType = st
				rec.ScanMode = inferScanMode(st)
				exam, series, scan := m[2], m[3], m[4]
				if exam != "0" || series != "0" || scan != "0" {
					rec.ExamNumber = exam
					rec.SeriesNumber = series
					rec.ScanNumber = scan
					rec.ExamSeriesScan = fmt.Sprintf("%s/%s/%s", exam, series, scan)
				}
				continue
			}
		}

		if rec.ErmesCode == "" && containsFoldASCII(line, "ermes") {
			if m := reErmesHash.FindStringSubmatch(line); len(m) > 1 {
				rec.ErmesCode = strings.TrimSpace(m[1])
				continue
			}
		}

		if containsFoldASCII(line, "device") {
			if m := reDevice.FindStringSubmatch(line); len(m) > 1 {
				rec.Device = strings.TrimSpace(m[1])
				continue
			}
		}

		if containsFoldASCII(line, "serial number") {
			if m := reSerialNumber.FindStringSubmatch(line); len(m) > 1 {
				rec.SerialNumber = strings.TrimSpace(m[1])
				continue
			}
		}

		if containsFoldASCII(line, "tube ") {
			if m := reTubeHealthIndex.FindStringSubmatch(line); len(m) > 1 {
				rec.TubeHealthIndex = strings.TrimSpace(m[1])
				continue
			}
			if m := reTubeHeatLoad.FindStringSubmatch(line); len(m) > 1 {
				rec.TubeHeatLoad = strings.TrimSpace(m[1])
				continue
			}
			if m := reTubeTemp.FindStringSubmatch(line); len(m) > 1 {
				rec.TubeTemperature = strings.TrimSpace(m[1])
				if strings.Contains(line, "Warmup") || strings.Contains(line, "Warm up") || strings.Contains(line, "WarmupII") {
					nonMetaLines = append(nonMetaLines, line)
					continue
				}
				continue
			}
		}

		if containsFoldASCII(line, "accumulated scans") {
			if m := reScans.FindStringSubmatch(line); len(m) > 1 {
				rec.AccumulatedScans = strings.TrimSpace(m[1])
				continue
			}
		}

		if containsFoldASCII(line, "total slice count") {
			if m := reSlices.FindStringSubmatch(line); len(m) > 1 {
				rec.TotalSliceCount = strings.TrimSpace(m[1])
				continue
			}
		}

		if containsFoldASCII(line, "mas") || containsFoldASCII(line, "reports a total of") {
			if m := reMasAccumulated.FindStringSubmatch(line); len(m) > 1 {
				val := m[1]
				if val == "" && len(m) > 2 {
					val = m[2]
				}
				rec.MasAccumulated = strings.TrimSpace(val)
				continue
			}
		}

		if containsFoldASCII(line, "gantry revolutions") {
			if m := reGantryRevolutions.FindStringSubmatch(line); len(m) > 1 {
				rec.GantryRevolutions = strings.TrimSpace(m[1])
				continue
			}
		}

		// US-02: Extraer datos clínicos sin descartar la línea del mensaje completo
		if containsFoldASCII(line, "exam") && strings.Contains(line, "=") {
			if m := reExamSeriesKV.FindStringSubmatch(line); len(m) > 2 {
				if rec.ExamNumber == "" {
					rec.ExamNumber = m[1]
					rec.SeriesNumber = m[2]
					if len(m) > 3 && m[3] != "" {
						rec.ScanNumber = m[3]
						rec.ExamSeriesScan = fmt.Sprintf("%s/%s/%s", m[1], m[2], m[3])
					} else {
						rec.ExamSeriesScan = fmt.Sprintf("%s/%s", m[1], m[2])
					}
				}
			}
		}
		if containsFoldASCII(line, "numslices") {
			if m := reNumSlicesKV.FindStringSubmatch(line); len(m) > 1 {
				if n, err := strconv.Atoi(m[1]); err == nil {
					rec.CompletedImages = &n
				}
			}
		}
		if containsFoldASCII(line, "spective exam") {
			if m := reProspectiveExam.FindStringSubmatch(line); len(m) > 1 {
				if rec.ExamNumber == "" {
					rec.ExamNumber = m[1]
				}
				if len(m) > 2 && strings.TrimSpace(m[2]) != "" {
					rec.Protocol = strings.TrimSpace(m[2])
				}
			}
		}
		if containsFoldASCII(line, "series") && containsFoldASCII(line, "images") {
			if m := reSeriesImages.FindStringSubmatch(line); len(m) > 3 {
				if imgs, err := strconv.Atoi(m[3]); err == nil {
					isScout := containsFoldASCII(line, "(scout)")
					if !isScout {
						nonScoutImagesTotal += imgs
						hasNonScoutSeriesImages = true
						if rec.SeriesNumber == "" {
							rec.SeriesNumber = m[1]
						}
						if m[2] != "" && rec.ScanNumber == "" {
							rec.ScanNumber = m[2]
						}
					} else {
						scoutImagesTotal += imgs
					}
				}
			}
		}

		nonMetaLines = append(nonMetaLines, line)
	}

	if hasNonScoutSeriesImages {
		val := nonScoutImagesTotal
		rec.CompletedImages = &val
		if rec.ScanMode == "" {
			rec.ScanMode = "Helical"
		}
	} else if scoutImagesTotal > 0 && rec.CompletedImages == nil {
		val := scoutImagesTotal
		rec.CompletedImages = &val
	}

	formatted, iso, raw, epoch := ParseAndFormatTimestamp(rawDateFound, rec.Epoch)
	rec.Date = raw
	rec.Timestamp = formatted
	rec.TimestampISO = iso
	rec.TimestampRaw = raw
	rec.Epoch = epoch

	rec.Message = strings.Join(nonMetaLines, " ")

	// US-02: Extracción adicional sobre el mensaje consolidado
	extractClinicalEvidenceFromMessage(&rec)

	// Detección y enriquecimiento para Resonancia Magnética (MRI)
	isMRI := rec.Host == "lx-mr" || strings.Contains(rec.Message, "Multicoil") || strings.Contains(rec.Message, "Prescan") || strings.Contains(rec.Message, "GradCoil")
	if isMRI {
		rec.ModalityTag = "MRI"
		// En GE Signa LX/Mx (gesys_lx-mr.log), los códigos raw de severidad se invierten respecto a CT99:
		// 1 = Error/Crítico (Hard), 2 = Advertencia (Soft), 4 = Info/Aviso, 6 = Alerta de Sistema (geSyslogd)
		switch rec.SeverityCode {
		case 1:
			rec.SeverityCode = 3
			rec.Severity = "Pri/Hard"
		case 2:
			rec.SeverityCode = 2
			rec.Severity = "Pri/Soft"
		case 4:
			rec.SeverityCode = 1
			rec.Severity = "Info"
		case 6:
			rec.SeverityCode = 2
			rec.Severity = "Pri/Soft"
		}
	} else if strings.Contains(rec.Host, "ct99") || strings.Contains(strings.ToLower(rec.Host), "table") ||
		strings.Contains(strings.ToLower(rec.Host), "jedi") || strings.Contains(strings.ToLower(rec.Host), "das") ||
		strings.Contains(rec.Message, "Tube") || strings.Contains(rec.Message, "Gantry") || rec.ExamSeriesScan != "" {
		rec.ModalityTag = "CT"
	}

	// 1. Fallo de polarización de multicoil (Multicoil Bias Fault Detected - Open Circuit)
	if strings.Contains(rec.Message, "Multicoil Bias Fault") {
		rec.ModalityTag = "MRI"
		rec.MRICategory = "MULTICOIL_BIAS_FAULT"
		rec.Severity = "Pri/Hard"
		rec.SeverityCode = 3
		if m := reMRMulticoilChannel.FindStringSubmatch(rec.Message); len(m) > 1 {
			rec.MulticoilChannel = strings.TrimSpace(m[1])
		}
		if m := reMRMulticoilVal.FindStringSubmatch(rec.Message); len(m) > 2 {
			rec.MulticoilCurrent = fmt.Sprintf("%s (Límite: %s)", strings.TrimSpace(m[1]), strings.TrimSpace(m[2]))
		}
		if m := reMRFailedMask.FindStringSubmatch(rec.Message); len(m) > 1 {
			rec.MulticoilMask = strings.TrimSpace(m[1])
		}
	}

	// 2. Fallo de módulo de prescan o camilla no alineada
	if strings.Contains(rec.Message, "Table not at scan plane") {
		rec.ModalityTag = "MRI"
		rec.MRICategory = "TABLE_INTERLOCK"
		rec.PrescanStatus = "TABLE_NOT_AT_SCAN_PLANE"
		if rec.SeverityCode < 2 {
			rec.SeverityCode = 2
			rec.Severity = "Pri/Soft"
		}
	} else if strings.Contains(rec.Message, "Manual Prescan failed") || strings.Contains(rec.Message, "Auto Prescan failed") || strings.Contains(rec.Message, "Prescan failed") {
		rec.ModalityTag = "MRI"
		rec.MRICategory = "PRESCAN_FAILURE"
		rec.PrescanStatus = "PRESCAN_FAILED"
		rec.SeverityCode = 3
		rec.Severity = "Pri/Hard"
	}

	// 3. Contadores de adquisición (No of Successful Scan / Failed Scan)
	if strings.Contains(rec.Message, "Successful Scan") {
		if m := reMRScanCounters.FindStringSubmatch(rec.Message); len(m) > 2 {
			rec.ModalityTag = "MRI"
			rec.MRICategory = "SCAN_COUNTERS"
			succ, _ := strconv.Atoi(m[1])
			fail, _ := strconv.Atoi(m[2])
			rec.SuccessfulScans = &succ
			rec.FailedScans = &fail
		}
	}

	// 4. Arranque del sistema o modo servicio
	if rec.MRICategory == "" && isMRI {
		if strings.Contains(rec.Message, "System Up.") {
			rec.MRICategory = "SYSTEM_STARTUP"
		} else if strings.Contains(rec.Message, "GE-Service Mode") {
			rec.MRICategory = "SERVICE_MODE"
		}
	}

	// US-03: Clasificación en las 4 categorías de alarma (Crítica, Mayor, Menor, Warning) o Info
	cat, lbl, isAlarm, reason := ClassifyAlarmCategory(&rec)
	rec.AlarmCategory = cat
	rec.AlarmCategoryLbl = lbl
	rec.IsAlarm = isAlarm
	rec.AlarmRuleReason = reason

	return rec
}

// inferScanMode extrae la modalidad de barrido desde ScanType.
func inferScanMode(scanType string) string {
	lower := strings.ToLower(scanType)
	switch {
	case strings.Contains(lower, "helical"):
		return "Helical"
	case strings.Contains(lower, "scout"):
		return "Scout"
	case strings.Contains(lower, "axial"):
		return "Axial"
	case strings.Contains(lower, "cine"):
		return "Cine"
	default:
		return ""
	}
}

// extractClinicalEvidenceFromMessage extrae métricas clínicas/mecánicas del cuerpo del mensaje (US-02).
// Optimizado en US-16 con guardas rápidas sin asignaciones antes de invocar expresiones regulares.
func extractClinicalEvidenceFromMessage(rec *GELogRecord) {
	msg := rec.Message
	if msg == "" {
		return
	}

	// 1. Triple Exam/Series/Scan de respaldo si aparece dentro del mensaje
	if rec.ExamSeriesScan == "" && strings.Contains(msg, "/") {
		if m := reGenericTriple.FindStringSubmatch(msg); len(m) > 3 {
			if m[1] != "0" || m[2] != "0" || m[3] != "0" {
				rec.ExamNumber = m[1]
				rec.SeriesNumber = m[2]
				rec.ScanNumber = m[3]
				rec.ExamSeriesScan = fmt.Sprintf("%s/%s/%s", m[1], m[2], m[3])
			}
		}
	}

	// 2. Canal de embrague o canal genérico (ej. "Cradle clutch line forward 2 is disconnected.")
	if rec.Channel == "" {
		if containsFoldASCII(msg, "clutch line") {
			if m := reClutchChannel.FindStringSubmatch(msg); len(m) > 1 {
				rec.Channel = m[1]
			}
		} else if containsFoldASCII(msg, "channel") || containsFoldASCII(msg, "canal") || containsFoldASCII(msg, "ch ") || containsFoldASCII(msg, "ch:") {
			if m := reGenericChannel.FindStringSubmatch(msg); len(m) > 1 {
				rec.Channel = m[1]
			}
		}
	}

	// 3. Evidencia de colimador / Filtro B (motor, encoder, objetivo)
	if containsFoldASCII(msg, "motor") {
		if m := reMotorPos.FindStringSubmatch(msg); len(m) > 1 {
			if v, err := strconv.Atoi(m[1]); err == nil {
				rec.MotorPosition = &v
			}
		}
	}
	if containsFoldASCII(msg, "encoder") {
		if m := reEncoderPos.FindStringSubmatch(msg); len(m) > 1 {
			if v, err := strconv.Atoi(m[1]); err == nil {
				rec.EncoderPosition = &v
			}
		}
	}
	if containsFoldASCII(msg, "target") || containsFoldASCII(msg, "commanded") || containsFoldASCII(msg, "cmd") ||
		containsFoldASCII(msg, "desired") || containsFoldASCII(msg, "goal") || containsFoldASCII(msg, "objetivo") {
		if m := reTargetPos.FindStringSubmatch(msg); len(m) > 1 {
			if v, err := strconv.Atoi(m[1]); err == nil {
				rec.TargetPosition = &v
			}
		}
	}

	// 4. Evidencia de reserva / asignación de imágenes (bytes, imágenes solicitadas y asignadas)
	if containsFoldASCII(msg, "image space") {
		if m := reAllocBytes.FindStringSubmatch(msg); len(m) > 1 {
			if b, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				rec.RequestedBytes = &b
			}
		}
		if m := reAllocImages.FindStringSubmatch(msg); len(m) > 2 {
			if req, err := strconv.Atoi(m[1]); err == nil {
				rec.RequestedImages = &req
			}
			if alloc, err := strconv.Atoi(m[2]); err == nil {
				rec.AllocatedImages = &alloc
			}
		}
	}

	// 5. Imágenes helicoidales / completadas si aparecen en narrativa
	if rec.CompletedImages == nil && containsFoldASCII(msg, "image") {
		if m := reHelicalImages.FindStringSubmatch(msg); len(m) > 1 {
			if n, err := strconv.Atoi(m[1]); err == nil {
				rec.CompletedImages = &n
			}
		}
	}
	if rec.ScanMode == "" && containsFoldASCII(msg, "helical") {
		rec.ScanMode = "Helical"
	}
}

// ComputeMRILogStats calcula estadísticas consolidadas de eventos MRI sobre los registros parseados.
func ComputeMRILogStats(records []GELogRecord) MRILogStats {
	stats := MRILogStats{
		TotalRecords: len(records),
	}
	for _, r := range records {
		if r.SeverityCode >= 3 {
			stats.CriticalCount++
		} else if r.SeverityCode == 2 {
			stats.WarningCount++
		} else {
			stats.InfoCount++
		}

		switch r.MRICategory {
		case "MULTICOIL_BIAS_FAULT":
			stats.MulticoilFaultsCount++
		case "PRESCAN_FAILURE":
			stats.PrescanFailuresCount++
		case "TABLE_INTERLOCK":
			stats.TableInterlocksCount++
		case "SCAN_COUNTERS":
			stats.ScanCounterEvents++
			if r.SuccessfulScans != nil {
				stats.TotalSuccessfulScans += *r.SuccessfulScans
			}
			if r.FailedScans != nil {
				stats.TotalFailedScans += *r.FailedScans
			}
		case "SYSTEM_STARTUP":
			if m := reMRSystemUpSW.FindStringSubmatch(r.Message); len(m) > 1 {
				stats.LastSoftwareVersion = strings.TrimSpace(m[1])
			}
		}
	}
	return stats
}
