package parser

import (
	"math"
	"net/http"
	"strconv"
	"strings"
)

// FilterOptions mapea las opciones de búsqueda y paginación recibidas desde la petición HTTP.
type FilterOptions struct {
	Severity      string `json:"severity"`       // Filtra por nivel numérico (ej: "2", "3") o texto ("Pri/Soft", "Error", "Warn")
	AlarmCategory string `json:"alarm_category"` // US-03: Filtra por las 4 categorías de alarma ("CRITICAL", "MAJOR", "MINOR", "WARNING", "INFO", "ALARMS")
	Host          string `json:"host"`           // Filtra por el host o subsistema (ej: "tubemgr", "tgp", "Table Gantry Processor")
	Search        string `json:"search"`         // Búsqueda por coincidencia de texto en mensaje, código Ermes, archivo .cxx, SR_ID, examen o dispositivo
	Device        string `json:"device"`         // Filtra por componente de hardware (ej: "X-Ray Tube")
	Date          string `json:"date"`           // Filtra por fecha (ej: "2026-09-14", "Sep  3", etc.)
	Category      string `json:"category"`       // Filtra por categoría MRI (ej: MULTICOIL_BIAS_FAULT, PRESCAN_FAILURE)
	Exam          string `json:"exam"`           // US-02: Filtra por examen o triple exam/series/scan (ej: "34865", "34865/1/1")
	ErmesCode     string `json:"ermes_code"`     // Filtra por código Ermes específico (ej: "260134640")
	Page          int    `json:"page"`           // Número de página actual (Default: 1)
	Limit         int    `json:"limit"`          // Cantidad de registros por página (Default: 20, Max: 100)
}

// PaginationMeta contiene los metadatos de paginación para el frontend (Next.js / React).
type PaginationMeta struct {
	TotalRecords int  `json:"total_records"`
	CurrentPage  int  `json:"current_page"`
	Limit        int  `json:"limit"`
	TotalPages   int  `json:"total_pages"`
	HasNext      bool `json:"has_next"`
	HasPrev      bool `json:"has_prev"`
}

// PaginatedLogsResponse es la estructura estándar devuelta a la API.
type PaginatedLogsResponse struct {
	Data       []GELogRecord  `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// ParseFilterOptions extrae y valida los parámetros query desde la petición HTTP (*http.Request).
func ParseFilterOptions(r *http.Request) FilterOptions {
	q := r.URL.Query()

	page := 1
	if pStr := q.Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
			page = p
		}
	}

	limit := 20
	if lStr := q.Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			if l > 200 {
				limit = 200
			} else {
				limit = l
			}
		}
	}

	ermesCode := strings.TrimSpace(q.Get("ermes_code"))
	if ermesCode == "" {
		ermesCode = strings.TrimSpace(q.Get("code"))
	}

	return FilterOptions{
		Severity:      strings.TrimSpace(q.Get("severity")),
		AlarmCategory: strings.TrimSpace(q.Get("alarm_category")),
		Host:          strings.TrimSpace(q.Get("host")),
		Device:        strings.TrimSpace(q.Get("device")),
		Search:        strings.TrimSpace(q.Get("search")),
		Date:          strings.TrimSpace(q.Get("date")),
		Category:      strings.TrimSpace(q.Get("category")),
		Exam:          strings.TrimSpace(q.Get("exam")),
		ErmesCode:     ermesCode,
		Page:          page,
		Limit:         limit,
	}
}

// ApplyFilters evalúa las condiciones de búsqueda en memoria mediante comprobaciones case-insensitive.
// Optimizado en US-16: pre-calcula todos los tokens/objetivos fuera del bucle y evita asignaciones por registro.
func ApplyFilters(records []GELogRecord, opts FilterOptions) []GELogRecord {
	if opts.Severity == "" && opts.AlarmCategory == "" && opts.Host == "" && opts.Device == "" &&
		opts.Search == "" && opts.Date == "" && opts.Category == "" && opts.Exam == "" && opts.ErmesCode == "" {
		return records
	}

	severityLower := strings.ToLower(opts.Severity)
	severityTargetNum, severityIsNum := -1, false
	if severityLower != "" {
		if n, err := strconv.Atoi(severityLower); err == nil {
			severityTargetNum = n
			severityIsNum = true
		}
	}

	alarmCatUpper := strings.ToUpper(strings.TrimSpace(opts.AlarmCategory))
	alarmFilterAllAlarms := alarmCatUpper == "ALARMS" || alarmCatUpper == "ALL_ALARMS"
	normalizedAlarmTarget := alarmCatUpper
	switch alarmCatUpper {
	case "CRITICA", "CRÍTICA", "CRITICAS", "CRÍTICAS":
		normalizedAlarmTarget = AlarmCategoryCritical
	case "MAYOR", "MAYORES":
		normalizedAlarmTarget = AlarmCategoryMajor
	case "MENOR", "MENORES":
		normalizedAlarmTarget = AlarmCategoryMinor
	case "WARNINGS", "AVISO", "AVISOS", "ADVERTENCIA", "ADVERTENCIAS":
		normalizedAlarmTarget = AlarmCategoryWarning
	}

	hostLower := strings.ToLower(opts.Host)
	deviceLower := strings.ToLower(opts.Device)
	searchLower := strings.ToLower(opts.Search)
	dateLower := strings.ToLower(opts.Date)
	categoryUpper := strings.ToUpper(opts.Category)
	examLower := strings.ToLower(opts.Exam)
	ermesLower := strings.ToLower(opts.ErmesCode)

	var ermesTokens []string
	if ermesLower != "" && strings.ContainsAny(ermesLower, ",; ") {
		rawTokens := strings.FieldsFunc(ermesLower, func(r rune) bool {
			return r == ',' || r == ';' || r == ' '
		})
		for _, tok := range rawTokens {
			if tok != "" {
				ermesTokens = append(ermesTokens, tok)
			}
		}
	}

	initCap := 64
	if len(records) < initCap {
		initCap = len(records)
	}
	filtered := make([]GELogRecord, 0, initCap)

	for i := range records {
		rec := &records[i]

		// 1b. Filtro por las 4 categorías de alarma normalizadas (US-03) — evaluación O(1) más selectiva primero
		if alarmCatUpper != "" {
			recCat := rec.AlarmCategory
			if recCat == "" {
				tmp := *rec
				recCat, _, _, _ = ClassifyAlarmCategory(&tmp)
			}
			if alarmFilterAllAlarms {
				if recCat == AlarmCategoryInfo {
					continue
				}
			} else if !strings.EqualFold(recCat, normalizedAlarmTarget) {
				continue
			}
		}

		// 6. Filtro por Código Ermes (alta selectividad, evaluado temprano)
		if ermesLower != "" {
			if len(ermesTokens) > 0 {
				matchedCode := false
				for _, tok := range ermesTokens {
					if containsFoldASCII(rec.ErmesCode, tok) {
						matchedCode = true
						break
					}
				}
				if !matchedCode {
					continue
				}
			} else if !containsFoldASCII(rec.ErmesCode, ermesLower) {
				continue
			}
		}

		// 1. Filtro por Severity (soporta código numérico o nombres comunes GE)
		if severityLower != "" {
			matchSeverity := false
			if severityIsNum && rec.SeverityCode == severityTargetNum {
				matchSeverity = true
			} else if containsFoldASCII(rec.Severity, severityLower) ||
				containsFoldASCII(rec.OriginalSeverity, severityLower) ||
				containsFoldASCII(rec.ExceptionClass, severityLower) {
				matchSeverity = true
			} else {
				switch severityLower {
				case "1", "info", "diag":
					matchSeverity = rec.SeverityCode == 1
				case "2", "warn", "warning", "pri/soft", "soft":
					matchSeverity = rec.SeverityCode == 2 ||
						containsFoldASCII(rec.Severity, "soft") ||
						containsFoldASCII(rec.Severity, "warn")
				case "3", "error", "pri/hard", "hard":
					matchSeverity = rec.SeverityCode == 3 ||
						containsFoldASCII(rec.Severity, "hard") ||
						containsFoldASCII(rec.Severity, "error")
				case "4", "fatal":
					matchSeverity = rec.SeverityCode == 4 ||
						containsFoldASCII(rec.Severity, "fatal")
				}
			}
			if !matchSeverity {
				continue
			}
		}

		// 2. Filtro por Host / Subsistema
		if hostLower != "" {
			if !containsFoldASCII(rec.Host, hostLower) &&
				!containsFoldASCII(rec.Process, hostLower) {
				continue
			}
		}

		// 3. Filtro por Device
		if deviceLower != "" {
			if !containsFoldASCII(rec.Device, deviceLower) {
				continue
			}
		}

		// 4. Filtro por Fecha (comprueba en fecha formateada, ISO, raw o campo date)
		if dateLower != "" {
			if !containsFoldASCII(rec.Timestamp, dateLower) &&
				!containsFoldASCII(rec.TimestampRaw, dateLower) &&
				!containsFoldASCII(rec.Date, dateLower) {
				continue
			}
		}

		// 5. Filtro por Examen / Serie / Scan / Protocolo / ScanSeqID (US-02 / US-14)
		if examLower != "" {
			if !containsFoldASCII(rec.ExamSeriesScan, examLower) &&
				!containsFoldASCII(rec.ExamNumber, examLower) &&
				!containsFoldASCII(rec.ScanSeqID, examLower) &&
				!containsFoldASCII(rec.Protocol, examLower) {
				continue
			}
		}

		// 8. Filtro por Categoría MRI (ej: MULTICOIL_BIAS_FAULT, PRESCAN_FAILURE, SCAN_COUNTERS)
		if categoryUpper != "" {
			if !strings.EqualFold(rec.MRICategory, categoryUpper) {
				continue
			}
		}

		// 7. Búsqueda por coincidencia de texto (Search)
		if searchLower != "" {
			matchSearch := containsFoldASCII(rec.Message, searchLower) ||
				containsFoldASCII(rec.ErmesCode, searchLower) ||
				containsFoldASCII(rec.SourceFile, searchLower) ||
				containsFoldASCII(rec.SRID, searchLower) ||
				containsFoldASCII(rec.Device, searchLower) ||
				containsFoldASCII(rec.ExamSeriesScan, searchLower) ||
				containsFoldASCII(rec.ExamNumber, searchLower) ||
				containsFoldASCII(rec.ExceptionClass, searchLower) ||
				containsFoldASCII(rec.OriginalSeverity, searchLower) ||
				strings.Contains(strings.ToLower(rec.AlarmCategoryLbl), searchLower)
			if !matchSearch {
				continue
			}
		}

		filtered = append(filtered, *rec)
	}

	return filtered
}

// PaginateRecords corta el slice filtrado usando la fórmula start = (page - 1) * limit
// evitando errores de index out of range.
func PaginateRecords(records []GELogRecord, page, limit int) ([]GELogRecord, PaginationMeta) {
	total := len(records)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 200 {
		limit = 200
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	startIndex := (page - 1) * limit
	if startIndex >= total {
		return []GELogRecord{}, PaginationMeta{
			TotalRecords: total,
			CurrentPage:  page,
			Limit:        limit,
			TotalPages:   totalPages,
			HasNext:      false,
			HasPrev:      page > 1,
		}
	}

	endIndex := startIndex + limit
	if endIndex > total {
		endIndex = total
	}

	paged := records[startIndex:endIndex]

	return paged, PaginationMeta{
		TotalRecords: total,
		CurrentPage:  page,
		Limit:        limit,
		TotalPages:   totalPages,
		HasNext:      page < totalPages,
		HasPrev:      page > 1,
	}
}
