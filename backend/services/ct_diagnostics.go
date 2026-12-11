package services

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"mitfv2/internal/parser"
)

// CTDiagnosticThresholds define los umbrales y ventanas temporales versionados del motor de diagnóstico CT.
type CTDiagnosticThresholds struct {
	CollimatorWindowSeconds       int `json:"collimator_window_seconds"`
	ImageReservationWindowSeconds int `json:"image_reservation_window_seconds"`
	PDUJediWindowSeconds          int `json:"pdu_jedi_window_seconds"`
	ClutchRecurrenceMinCount      int `json:"clutch_recurrence_min_count"`
	OperatorStopWindowSeconds     int `json:"operator_stop_window_seconds"`
	ClutchStudyWindowSeconds      int `json:"clutch_study_window_seconds"`
	TopRawCodesLimit              int `json:"top_raw_codes_limit"`
}

// DefaultCTDiagnosticThresholds retorna los umbrales recomendados para GE Revolution EVO (gesys_ct99.log).
func DefaultCTDiagnosticThresholds() CTDiagnosticThresholds {
	return CTDiagnosticThresholds{
		CollimatorWindowSeconds:       5,
		ImageReservationWindowSeconds: 5,
		PDUJediWindowSeconds:          15,
		ClutchRecurrenceMinCount:      10,
		OperatorStopWindowSeconds:     5,
		ClutchStudyWindowSeconds:      1800,
		TopRawCodesLimit:              50,
	}
}

// RawCodeCountEntry representa el conteo bruto sin deduplicación por código Ermes (US-04).
type RawCodeCountEntry struct {
	ErmesCode          string  `json:"ermes_code"`
	Count              int     `json:"count"`
	Percentage         float64 `json:"percentage"`
	AlarmCategory      string  `json:"alarm_category"`
	AlarmCategoryLabel string  `json:"alarm_category_label"`
	IsAlarm            bool    `json:"is_alarm"`
	PrimaryHost        string  `json:"primary_host"`
	PrimaryProcess     string  `json:"primary_process,omitempty"`
	ExceptionClass     string  `json:"exception_class,omitempty"`
	OriginalSeverity   string  `json:"original_severity,omitempty"`
	FirstTimestamp     string  `json:"first_timestamp,omitempty"`
	LastTimestamp      string  `json:"last_timestamp,omitempty"`
	SampleMessage      string  `json:"sample_message,omitempty"`
}

// RawCountsSummary separa explícitamente el conteo bruto de registros de los incidentes agrupados (US-04).
type RawCountsSummary struct {
	TotalRawRecords       int                 `json:"total_raw_records"`
	DistinctCodes         int                 `json:"distinct_codes"`
	Deduplicated          bool                `json:"deduplicated"`
	GroupedIncidentsCount int                 `json:"grouped_incidents_count"`
	MethodologicalNote    string              `json:"methodological_note"`
	CodeCounts            []RawCodeCountEntry `json:"code_counts"`
}

// IncidentEventRef conserva la trazabilidad forense y contexto de estudio de cada evento vinculado (US-01..US-13).
type IncidentEventRef struct {
	SRID               string `json:"sr_id"`
	ErmesCode          string `json:"ermes_code"`
	Timestamp          string `json:"timestamp"`
	TimestampRaw       string `json:"timestamp_raw,omitempty"`
	Epoch              int64  `json:"epoch"`
	EventSeq           int    `json:"event_seq"`
	Host               string `json:"host"`
	Process            string `json:"process,omitempty"`
	SystemFunction     string `json:"system_function,omitempty"`
	SourceFile         string `json:"source_file,omitempty"`
	SourceFilename     string `json:"source_filename,omitempty"`
	FileSHA256         string `json:"file_sha256,omitempty"`
	AlarmCategory      string `json:"alarm_category"`
	AlarmCategoryLabel string `json:"alarm_category_label"`
	AlarmRuleReason    string `json:"alarm_rule_reason,omitempty"`
	ExceptionClass     string `json:"exception_class,omitempty"`
	OriginalSeverity   string `json:"original_severity,omitempty"`
	Severity           string `json:"severity"`
	SeverityCode       int    `json:"severity_code,omitempty"`
	ExamSeriesScan     string `json:"exam_series_scan,omitempty"`
	ExamNumber         string `json:"exam_number,omitempty"`
	ScanType           string `json:"scan_type,omitempty"`
	ScanMode           string `json:"scan_mode,omitempty"`
	Protocol           string `json:"protocol,omitempty"`
	ScanSeqID          string `json:"scan_seq_id,omitempty"`
	Channel            string `json:"channel,omitempty"`
	MotorPosition      *int   `json:"motor_position,omitempty"`
	EncoderPosition    *int   `json:"encoder_position,omitempty"`
	TargetPosition     *int   `json:"target_position,omitempty"`
	RequestedBytes     *int64 `json:"requested_bytes,omitempty"`
	RequestedImages    *int   `json:"requested_images,omitempty"`
	AllocatedImages    *int   `json:"allocated_images,omitempty"`
	CompletedImages    *int   `json:"completed_images,omitempty"`
	Device             string `json:"device,omitempty"`
	SerialNumber       string `json:"serial_number,omitempty"`
	LineStart          int    `json:"line_start,omitempty"`
	LineEnd            int    `json:"line_end,omitempty"`
	ByteOffset         int64  `json:"byte_offset"`
	ByteLength         int    `json:"byte_length,omitempty"`
	Message            string `json:"message"`
	RawBlock           string `json:"raw_block,omitempty"`
}

// CTDiagnosticIncident describe un incidente correlacionado/agrupado de forma auditable.
type CTDiagnosticIncident struct {
	ID                  string                 `json:"id"`
	CaseCode            string                 `json:"case_code"`
	USRef               string                 `json:"us_ref"`
	Title               string                 `json:"title"`
	AlarmCategory       string                 `json:"alarm_category"`
	AlarmCategoryLabel  string                 `json:"alarm_category_label"`
	Detected            bool                   `json:"detected"`
	EpisodeCount        int                    `json:"episode_count"`
	RelatedEventsCount  int                    `json:"related_events_count"`
	PercentageOfTotal   float64                `json:"percentage_of_total"`
	TimeWindowStart     string                 `json:"time_window_start,omitempty"`
	TimeWindowEnd       string                 `json:"time_window_end,omitempty"`
	FirstEpoch          int64                  `json:"first_epoch,omitempty"`
	LastEpoch           int64                  `json:"last_epoch,omitempty"`
	ExamSeriesScan      string                 `json:"exam_series_scan,omitempty"`
	Impact              string                 `json:"impact"`
	Hypothesis          string                 `json:"hypothesis"`
	ConfirmationStatus  string                 `json:"confirmation_status"`
	MethodologicalNotes []string               `json:"methodological_notes,omitempty"`
	Evidence            map[string]interface{} `json:"evidence,omitempty"`
	ManualRefID         string                 `json:"manual_ref_id,omitempty"`
	ManualReference     string                 `json:"manual_reference,omitempty"`
	RelatedEvents       []IncidentEventRef     `json:"related_events,omitempty"`
}

// ClutchAnalysis (US-05): Caso 1 — Mesa / Embrague (260134640 y 260134642).
type ClutchAnalysis struct {
	Detected            bool               `json:"detected"`
	Recurrent           bool               `json:"recurrent"`
	Code260134640Count  int                `json:"code_260134640_count"`
	Code260134642Count  int                `json:"code_260134642_count"`
	TotalClutchWarnings int                `json:"total_clutch_warnings"`
	PercentageOfTotal   float64            `json:"percentage_of_total"`
	ChannelsDetected    []string           `json:"channels_detected"`
	FirstTimestamp      string             `json:"first_timestamp,omitempty"`
	LastTimestamp       string             `json:"last_timestamp,omitempty"`
	Impact              string             `json:"impact"`
	Hypothesis          string             `json:"hypothesis"`
	ConfirmationStatus  string             `json:"confirmation_status"`
	MethodologicalNote  string             `json:"methodological_note"`
	ManualReference     string             `json:"manual_reference"`
	SampleEvents        []IncidentEventRef `json:"sample_events"`
}

// FilterBEpisode representa un episodio correlacionado de Colimador / Filtro B + CCB + Aborto (US-06).
type FilterBEpisode struct {
	EpisodeID          string             `json:"episode_id"`
	TimestampStart     string             `json:"timestamp_start"`
	TimestampEnd       string             `json:"timestamp_end"`
	ExamSeriesScan     string             `json:"exam_series_scan,omitempty"`
	SameSecondTie      bool               `json:"same_second_tie"`
	OrderingWarning    string             `json:"ordering_warning,omitempty"`
	MotorPosition      *int               `json:"motor_position,omitempty"`
	EncoderPosition    *int               `json:"encoder_position,omitempty"`
	TargetPosition     *int               `json:"target_position,omitempty"`
	EncoderTargetDelta *int               `json:"encoder_target_delta,omitempty"`
	MotorTargetDelta   *int               `json:"motor_target_delta,omitempty"`
	HasFilterBFault    bool               `json:"has_filter_b_fault"`
	HasCCBNotification bool               `json:"has_ccb_notification"`
	HasScanAbort       bool               `json:"has_scan_abort"`
	CodesPresent       []string           `json:"codes_present"`
	Impact             string             `json:"impact"`
	Hypothesis         string             `json:"hypothesis"`
	ConfirmationStatus string             `json:"confirmation_status"`
	ManualReference    string             `json:"manual_reference"`
	Events             []IncidentEventRef `json:"events"`
}

// FilterBAnalysis (US-06): Caso 2 — Filtro B / Aborto de escaneo.
type FilterBAnalysis struct {
	Detected          bool             `json:"detected"`
	TotalEpisodes     int              `json:"total_episodes"`
	TotalLinkedEvents int              `json:"total_linked_events"`
	Episodes          []FilterBEpisode `json:"episodes"`
}

// ImageReservationEpisode representa un fallo correlacionado de reserva de imágenes (US-07).
type ImageReservationEpisode struct {
	EpisodeID          string             `json:"episode_id"`
	TimestampStart     string             `json:"timestamp_start"`
	TimestampEnd       string             `json:"timestamp_end"`
	ExamSeriesScan     string             `json:"exam_series_scan,omitempty"`
	RequestedBytes     *int64             `json:"requested_bytes,omitempty"`
	RequestedImages    *int               `json:"requested_images,omitempty"`
	AllocatedImages    *int               `json:"allocated_images,omitempty"`
	CodesPresent       []string           `json:"codes_present"`
	SequenceComplete   bool               `json:"sequence_complete"`
	Impact             string             `json:"impact"`
	Hypothesis         string             `json:"hypothesis"`
	ConfirmationStatus string             `json:"confirmation_status"`
	ManualReference    string             `json:"manual_reference"`
	Events             []IncidentEventRef `json:"events"`
}

// ImageReservationAnalysis (US-07): Caso 3 — Fallo de Reserva de Imágenes.
type ImageReservationAnalysis struct {
	Detected           bool                      `json:"detected"`
	TotalEpisodes      int                       `json:"total_episodes"`
	TotalFailedEvents  int                       `json:"total_failed_events"`
	MaxRequestedBytes  int64                     `json:"max_requested_bytes"`
	MaxRequestedImages int                       `json:"max_requested_images"`
	Episodes           []ImageReservationEpisode `json:"episodes"`
}

// PDUJediEpisode representa un episodio agrupado de cascada PDU / JEDI / Rotor (US-08).
type PDUJediEpisode struct {
	EpisodeID          string             `json:"episode_id"`
	TimestampStart     string             `json:"timestamp_start"`
	TimestampEnd       string             `json:"timestamp_end"`
	FirstEpoch         int64              `json:"first_epoch"`
	LastEpoch          int64              `json:"last_epoch"`
	DurationSeconds    int64              `json:"duration_seconds"`
	CodesPresent       []string           `json:"codes_present"`
	MissingCodes       []string           `json:"missing_codes"`
	CompleteCascade    bool               `json:"complete_cascade"`
	HasKSSOpen         bool               `json:"has_kss_open"`
	HasDCBusError      bool               `json:"has_dc_bus_error"`
	HasGateSupplyError bool               `json:"has_gate_supply_error"`
	HasHEMITError      bool               `json:"has_hemit_error"`
	HasRotorStop       bool               `json:"has_rotor_stop"`
	Impact             string             `json:"impact"`
	Hypothesis         string             `json:"hypothesis"`
	ConfirmationStatus string             `json:"confirmation_status"`
	ManualReference    string             `json:"manual_reference"`
	Events             []IncidentEventRef `json:"events"`
}

// PDUJediAnalysis (US-08): Caso 4 — Cascada PDU / JEDI.
type PDUJediAnalysis struct {
	Detected           bool             `json:"detected"`
	TotalEpisodes      int              `json:"total_episodes"`
	TotalCascadeEvents int              `json:"total_cascade_events"`
	Episodes           []PDUJediEpisode `json:"episodes"`
}

// CTCasesDetail agrupa el detalle técnico por cada caso de referencia implementado (US-05..US-09).
type CTCasesDetail struct {
	MesaEmbrague           ClutchAnalysis           `json:"mesa_embrague"`
	FiltroBAborto          FilterBAnalysis          `json:"filtro_b_aborto"`
	ReservaImagenes        ImageReservationAnalysis `json:"reserva_imagenes"`
	PDUJedi                PDUJediAnalysis          `json:"pdu_jedi"`
	ControlFalsosPositivos FalsePositiveControl     `json:"control_falsos_positivos"`
}

// CTDiagnosticReport es el reporte diagnóstico auditable y reproducible para GE CT99 (US-04..US-10).
type CTDiagnosticReport struct {
	Status           string                     `json:"status"`
	GeneratedAt      string                     `json:"generated_at"`
	MITFVersion      string                     `json:"mitf_version"`
	Thresholds       CTDiagnosticThresholds     `json:"thresholds"`
	FileMeta         parser.FileTraceMeta       `json:"file_meta"`
	AlarmSummary     parser.AlarmCategoryCounts `json:"alarm_summary"`
	RawCountsSummary RawCountsSummary           `json:"raw_counts_summary"`
	GroupedIncidents []CTDiagnosticIncident     `json:"grouped_incidents"`
	Cases            CTCasesDetail              `json:"cases"`
	KnowledgeBase    parser.CTKnowledgeBaseMeta `json:"knowledge_base"`
	ServerInfo       map[string]interface{}     `json:"server_info,omitempty"`
}

// AnalyzeCT99Diagnostics ejecuta el motor completo de conteo bruto (US-04) y detección/correlación
// de incidentes de los casos 1 al 4 (US-05..US-08) sobre el contenido íntegro de gesys_ct99.log.
func AnalyzeCT99Diagnostics(content string, filename string, thresholds CTDiagnosticThresholds) (*CTDiagnosticReport, error) {
	if thresholds.CollimatorWindowSeconds <= 0 {
		thresholds.CollimatorWindowSeconds = DefaultCTDiagnosticThresholds().CollimatorWindowSeconds
	}
	if thresholds.ImageReservationWindowSeconds <= 0 {
		thresholds.ImageReservationWindowSeconds = DefaultCTDiagnosticThresholds().ImageReservationWindowSeconds
	}
	if thresholds.PDUJediWindowSeconds <= 0 {
		thresholds.PDUJediWindowSeconds = DefaultCTDiagnosticThresholds().PDUJediWindowSeconds
	}
	if thresholds.ClutchRecurrenceMinCount <= 0 {
		thresholds.ClutchRecurrenceMinCount = DefaultCTDiagnosticThresholds().ClutchRecurrenceMinCount
	}
	if thresholds.OperatorStopWindowSeconds <= 0 {
		thresholds.OperatorStopWindowSeconds = DefaultCTDiagnosticThresholds().OperatorStopWindowSeconds
	}
	if thresholds.ClutchStudyWindowSeconds <= 0 {
		thresholds.ClutchStudyWindowSeconds = DefaultCTDiagnosticThresholds().ClutchStudyWindowSeconds
	}

	records, fileMeta, alarmSummary, err := parser.ParseCT99WithMeta(content, filename, 0)
	if err != nil {
		return nil, err
	}

	return AnalyzeCT99DiagnosticsFromRecords(records, fileMeta, alarmSummary, thresholds), nil
}

// AnalyzeCT99DiagnosticsFromRecords ejecuta US-04..US-08 sobre registros ya parseados.
func AnalyzeCT99DiagnosticsFromRecords(
	records []parser.GELogRecord,
	fileMeta parser.FileTraceMeta,
	alarmSummary parser.AlarmCategoryCounts,
	thresholds CTDiagnosticThresholds,
) *CTDiagnosticReport {
	if thresholds.CollimatorWindowSeconds <= 0 {
		thresholds.CollimatorWindowSeconds = 5
	}
	if thresholds.ImageReservationWindowSeconds <= 0 {
		thresholds.ImageReservationWindowSeconds = 5
	}
	if thresholds.PDUJediWindowSeconds <= 0 {
		thresholds.PDUJediWindowSeconds = 15
	}
	if thresholds.ClutchRecurrenceMinCount <= 0 {
		thresholds.ClutchRecurrenceMinCount = 10
	}
	if thresholds.OperatorStopWindowSeconds <= 0 {
		thresholds.OperatorStopWindowSeconds = 5
	}
	if thresholds.ClutchStudyWindowSeconds <= 0 {
		thresholds.ClutchStudyWindowSeconds = 1800
	}

	// US-04: Conteo bruto exacto por código sin deduplicación
	rawCodeCounts := buildRawCodeCounts(records, thresholds.TopRawCodesLimit)

	// US-05: Caso 1 — Mesa / Embrague
	clutch := analyzeClutchCase(records, thresholds)

	// US-06: Caso 2 — Filtro B / Aborto de escaneo
	filterB := analyzeFilterBCase(records, thresholds)

	// US-07: Caso 3 — Fallo de Reserva de Imágenes
	imgAlloc := analyzeImageReservationCase(records, thresholds)

	// US-08: Caso 4 — Cascada PDU / JEDI
	pduJedi := analyzePDUJediCase(records, thresholds)

	// US-09: Caso 5 — Control de Falsos Positivos (STOP operador + Estudios completados con avisos de embrague)
	falsePos := analyzeFalsePositivesCase(records, clutch, thresholds)

	// US-10: Base de Referencias Técnicas GE y Umbrales Versionados
	kbMeta := BuildCTKnowledgeBaseMeta(thresholds)

	// Consolidar incidentes agrupados ordenados por prioridad clínica (Crítica -> Mayor -> Menor -> Warning)
	grouped := buildGroupedIncidents(len(records), clutch, filterB, imgAlloc, pduJedi)

	rawSummary := RawCountsSummary{
		TotalRawRecords:       len(records),
		DistinctCodes:         alarmSummary.DistinctCodes,
		Deduplicated:          false,
		GroupedIncidentsCount: len(grouped),
		MethodologicalNote:    "El conteo bruto conserva el 100% de las repeticiones sin deduplicar eventos clínicos; los incidentes agrupados se presentan por separado. La frecuencia por sí sola no demuestra causalidad.",
		CodeCounts:            rawCodeCounts,
	}

	return &CTDiagnosticReport{
		Status:           "success",
		GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
		MITFVersion:      parser.MITFVersion,
		Thresholds:       thresholds,
		FileMeta:         fileMeta,
		AlarmSummary:     alarmSummary,
		RawCountsSummary: rawSummary,
		GroupedIncidents: grouped,
		Cases: CTCasesDetail{
			MesaEmbrague:           clutch,
			FiltroBAborto:          filterB,
			ReservaImagenes:        imgAlloc,
			PDUJedi:                pduJedi,
			ControlFalsosPositivos: falsePos,
		},
		KnowledgeBase: kbMeta,
	}
}

func roundPct(part int, total int) float64 {
	if total <= 0 {
		return 0
	}
	return math.Round((float64(part)/float64(total))*10000) / 100
}

func toIncidentEventRef(r parser.GELogRecord) IncidentEventRef {
	cat := r.AlarmCategory
	lbl := r.AlarmCategoryLbl
	reason := r.AlarmRuleReason
	if cat == "" {
		tmp := r
		cat, lbl, _, reason = parser.ClassifyAlarmCategory(&tmp)
	}
	return IncidentEventRef{
		SRID:               r.SRID,
		ErmesCode:          r.ErmesCode,
		Timestamp:          r.Timestamp,
		TimestampRaw:       r.TimestampRaw,
		Epoch:              r.Epoch,
		EventSeq:           r.EventSeq,
		Host:               r.Host,
		Process:            r.Process,
		SystemFunction:     r.SystemFunction,
		SourceFile:         r.SourceFile,
		SourceFilename:     r.SourceFilename,
		FileSHA256:         r.FileSHA256,
		AlarmCategory:      cat,
		AlarmCategoryLabel: lbl,
		AlarmRuleReason:    reason,
		ExceptionClass:     r.ExceptionClass,
		OriginalSeverity:   r.OriginalSeverity,
		Severity:           r.Severity,
		SeverityCode:       r.SeverityCode,
		ExamSeriesScan:     r.ExamSeriesScan,
		ExamNumber:         r.ExamNumber,
		ScanType:           r.ScanType,
		ScanMode:           r.ScanMode,
		Protocol:           r.Protocol,
		ScanSeqID:          r.ScanSeqID,
		Channel:            r.Channel,
		MotorPosition:      r.MotorPosition,
		EncoderPosition:    r.EncoderPosition,
		TargetPosition:     r.TargetPosition,
		RequestedBytes:     r.RequestedBytes,
		RequestedImages:    r.RequestedImages,
		AllocatedImages:    r.AllocatedImages,
		CompletedImages:    r.CompletedImages,
		Device:             r.Device,
		SerialNumber:       r.SerialNumber,
		LineStart:          r.LineStart,
		LineEnd:            r.LineEnd,
		ByteOffset:         r.ByteOffset,
		ByteLength:         r.ByteLength,
		Message:            r.Message,
		RawBlock:           r.RawBlock,
	}
}

// buildRawCodeCounts construye la distribución bruta exacta por código Ermes sin deduplicar (US-04).
func buildRawCodeCounts(records []parser.GELogRecord, topLimit int) []RawCodeCountEntry {
	type acc struct {
		entry      RawCodeCountEntry
		hostCounts map[string]int
	}

	byCode := make(map[string]*acc)
	total := len(records)

	for _, r := range records {
		code := strings.TrimSpace(r.ErmesCode)
		if code == "" {
			code = "(sin_codigo)"
		}
		item, exists := byCode[code]
		if !exists {
			cat := r.AlarmCategory
			lbl := r.AlarmCategoryLbl
			isAlarm := r.IsAlarm
			if cat == "" {
				tmp := r
				cat, lbl, isAlarm, _ = parser.ClassifyAlarmCategory(&tmp)
			}
			origSev := r.OriginalSeverity
			if origSev == "" {
				origSev = r.Severity
			}
			sample := strings.TrimSpace(r.Message)
			if len(sample) > 160 {
				sample = sample[:160] + "..."
			}
			item = &acc{
				entry: RawCodeCountEntry{
					ErmesCode:          code,
					AlarmCategory:      cat,
					AlarmCategoryLabel: lbl,
					IsAlarm:            isAlarm,
					PrimaryHost:        r.Host,
					PrimaryProcess:     r.Process,
					ExceptionClass:     r.ExceptionClass,
					OriginalSeverity:   origSev,
					FirstTimestamp:     r.Timestamp,
					LastTimestamp:      r.Timestamp,
					SampleMessage:      sample,
				},
				hostCounts: make(map[string]int),
			}
			byCode[code] = item
		}

		item.entry.Count++
		if r.Host != "" {
			item.hostCounts[r.Host]++
		}
		if r.Timestamp != "" {
			if item.entry.FirstTimestamp == "" || r.Timestamp < item.entry.FirstTimestamp {
				item.entry.FirstTimestamp = r.Timestamp
			}
			if item.entry.LastTimestamp == "" || r.Timestamp > item.entry.LastTimestamp {
				item.entry.LastTimestamp = r.Timestamp
			}
		}
	}

	out := make([]RawCodeCountEntry, 0, len(byCode))
	for _, item := range byCode {
		item.entry.Percentage = roundPct(item.entry.Count, total)
		bestHost := item.entry.PrimaryHost
		bestCnt := -1
		for h, c := range item.hostCounts {
			if c > bestCnt {
				bestCnt = c
				bestHost = h
			}
		}
		item.entry.PrimaryHost = bestHost
		out = append(out, item.entry)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].ErmesCode < out[j].ErmesCode
	})

	if topLimit > 0 && len(out) > topLimit {
		return out[:topLimit]
	}
	return out
}

// analyzeClutchCase implementa US-05: detección exacta de recurrencia de Mesa / Embrague (260134640 / 260134642).
func analyzeClutchCase(records []parser.GELogRecord, thresholds CTDiagnosticThresholds) ClutchAnalysis {
	res := ClutchAnalysis{
		ChannelsDetected:   []string{},
		SampleEvents:       []IncidentEventRef{},
		Impact:             "Avisos recurrentes en línea de embrague de camilla (Cradle clutch line forward/reverse). Su presencia repetida no implica por sí sola detención clínica si los estudios completan normalmente.",
		Hypothesis:         "Posible intermitencia en arnés de camilla, conectores, embrague electromagnético o tarjeta GTCB — hipótesis pendiente de medición eléctrica y verificación física en campo.",
		ConfirmationStatus: "pending_field_measurement",
		MethodologicalNote: "La frecuencia por sí sola no demuestra causalidad; el conteo bruto de avisos debe evaluarse junto a la continuidad operativa de estudios.",
		ManualReference:    func() string { _, r := manualRefForCase("MESA_EMBRAGUE"); return r }(),
	}

	channelSet := make(map[string]struct{})
	var firstFwd, lastFwd, firstRev, lastRev *parser.GELogRecord

	for i := range records {
		r := records[i]
		if r.ErmesCode != "260134640" && r.ErmesCode != "260134642" {
			continue
		}
		if r.ErmesCode == "260134640" {
			res.Code260134640Count++
			if firstFwd == nil {
				cp := r
				firstFwd = &cp
			}
			cp := r
			lastFwd = &cp
		} else {
			res.Code260134642Count++
			if firstRev == nil {
				cp := r
				firstRev = &cp
			}
			cp := r
			lastRev = &cp
		}

		if r.Channel != "" {
			channelSet[r.Channel] = struct{}{}
		}
		if r.Timestamp != "" {
			if res.FirstTimestamp == "" || r.Timestamp < res.FirstTimestamp {
				res.FirstTimestamp = r.Timestamp
			}
			if res.LastTimestamp == "" || r.Timestamp > res.LastTimestamp {
				res.LastTimestamp = r.Timestamp
			}
		}
	}

	res.TotalClutchWarnings = res.Code260134640Count + res.Code260134642Count
	res.Detected = res.TotalClutchWarnings > 0
	res.Recurrent = res.TotalClutchWarnings >= thresholds.ClutchRecurrenceMinCount
	res.PercentageOfTotal = roundPct(res.TotalClutchWarnings, len(records))

	for ch := range channelSet {
		res.ChannelsDetected = append(res.ChannelsDetected, ch)
	}
	sort.Strings(res.ChannelsDetected)

	// Conservar eventos muestra representativos (primero y último de cada código sin duplicar)
	seenOffset := make(map[int64]bool)
	for _, candidate := range []*parser.GELogRecord{firstFwd, firstRev, lastFwd, lastRev} {
		if candidate == nil {
			continue
		}
		if candidate.ByteOffset > 0 && seenOffset[candidate.ByteOffset] {
			continue
		}
		seenOffset[candidate.ByteOffset] = true
		res.SampleEvents = append(res.SampleEvents, toIncidentEventRef(*candidate))
	}

	return res
}

// analyzeFilterBCase implementa US-06: correlación Filtro B (260133189) -> CCB (260101023) -> Aborto (245043/245213).
func analyzeFilterBCase(records []parser.GELogRecord, thresholds CTDiagnosticThresholds) FilterBAnalysis {
	res := FilterBAnalysis{
		Episodes: []FilterBEpisode{},
	}

	isFilterBCode := func(code string) bool {
		return code == "260133189" || code == "260101023" || code == "245043" || code == "245213"
	}

	var relevant []parser.GELogRecord
	for _, r := range records {
		if isFilterBCode(r.ErmesCode) {
			relevant = append(relevant, r)
		}
	}
	if len(relevant) == 0 {
		return res
	}

	// Agrupar primero por ExamSeriesScan exacto; los que no tengan ExamSeriesScan se asocian por ventana temporal ±CollimatorWindowSeconds
	type cluster struct {
		examKey  string
		minEpoch int64
		maxEpoch int64
		events   []parser.GELogRecord
	}

	var clusters []*cluster
	byExam := make(map[string]*cluster)
	win := int64(thresholds.CollimatorWindowSeconds)

	for _, r := range relevant {
		if r.ExamSeriesScan != "" {
			if cl, ok := byExam[r.ExamSeriesScan]; ok {
				cl.events = append(cl.events, r)
				if r.Epoch > 0 && (cl.minEpoch == 0 || r.Epoch < cl.minEpoch) {
					cl.minEpoch = r.Epoch
				}
				if r.Epoch > cl.maxEpoch {
					cl.maxEpoch = r.Epoch
				}
				continue
			}
			cl := &cluster{
				examKey:  r.ExamSeriesScan,
				minEpoch: r.Epoch,
				maxEpoch: r.Epoch,
				events:   []parser.GELogRecord{r},
			}
			byExam[r.ExamSeriesScan] = cl
			clusters = append(clusters, cl)
		} else {
			// Asociar a cluster existente cercano en tiempo
			var matched *cluster
			for _, cl := range clusters {
				if r.Epoch > 0 && cl.minEpoch > 0 &&
					r.Epoch >= cl.minEpoch-win && r.Epoch <= cl.maxEpoch+win {
					matched = cl
					break
				}
			}
			if matched != nil {
				matched.events = append(matched.events, r)
				if r.Epoch > 0 && r.Epoch < matched.minEpoch {
					matched.minEpoch = r.Epoch
				}
				if r.Epoch > matched.maxEpoch {
					matched.maxEpoch = r.Epoch
				}
			} else {
				cl := &cluster{
					minEpoch: r.Epoch,
					maxEpoch: r.Epoch,
					events:   []parser.GELogRecord{r},
				}
				clusters = append(clusters, cl)
			}
		}
	}

	epIdx := 0
	for _, cl := range clusters {
		var hasFilterB, hasCCB, hasAbort bool
		codeSet := make(map[string]struct{})
		epochCounts := make(map[int64]int)

		var motorPos, encoderPos, targetPos *int
		var tsStart, tsEnd string

		for _, ev := range cl.events {
			codeSet[ev.ErmesCode] = struct{}{}
			if ev.Epoch > 0 {
				epochCounts[ev.Epoch]++
			}
			switch ev.ErmesCode {
			case "260133189":
				hasFilterB = true
			case "260101023":
				hasCCB = true
			case "245043", "245213":
				hasAbort = true
			}
			if motorPos == nil && ev.MotorPosition != nil {
				v := *ev.MotorPosition
				motorPos = &v
			}
			if encoderPos == nil && ev.EncoderPosition != nil {
				v := *ev.EncoderPosition
				encoderPos = &v
			}
			if targetPos == nil && ev.TargetPosition != nil {
				v := *ev.TargetPosition
				targetPos = &v
			}
			if ev.Timestamp != "" {
				if tsStart == "" || ev.Timestamp < tsStart {
					tsStart = ev.Timestamp
				}
				if tsEnd == "" || ev.Timestamp > tsEnd {
					tsEnd = ev.Timestamp
				}
			}
		}

		// Criterio anti-falso positivo: exigir fallo de Filtro B (260133189) o CCB (260101023) junto a aborto
		if !hasFilterB && !(hasCCB && hasAbort) {
			continue
		}

		epIdx++
		sameSecondTie := false
		for _, cnt := range epochCounts {
			if cnt >= 2 {
				sameSecondTie = true
				break
			}
		}

		var orderingWarning string
		if sameSecondTie {
			orderingWarning = "La marca de segundo compartida no establece orden físico entre los eventos correlacionados."
		}

		var encDelta, motDelta *int
		if encoderPos != nil && targetPos != nil {
			d := *encoderPos - *targetPos
			encDelta = &d
		}
		if motorPos != nil && targetPos != nil {
			d := *motorPos - *targetPos
			motDelta = &d
		}

		codes := orderedSubset([]string{"260133189", "260101023", "245043", "245213"}, codeSet)
		refs := make([]IncidentEventRef, 0, len(cl.events))
		for _, ev := range cl.events {
			refs = append(refs, toIncidentEventRef(ev))
		}

		ep := FilterBEpisode{
			EpisodeID:          fmt.Sprintf("FILTRO-B-%02d", epIdx),
			TimestampStart:     tsStart,
			TimestampEnd:       tsEnd,
			ExamSeriesScan:     cl.examKey,
			SameSecondTie:      sameSecondTie,
			OrderingWarning:    orderingWarning,
			MotorPosition:      motorPos,
			EncoderPosition:    encoderPos,
			TargetPosition:     targetPos,
			EncoderTargetDelta: encDelta,
			MotorTargetDelta:   motDelta,
			HasFilterBFault:    hasFilterB,
			HasCCBNotification: hasCCB,
			HasScanAbort:       hasAbort,
			CodesPresent:       codes,
			Impact:             "Aborto del escaneo vinculado por fallo de posicionamiento de Filtro B / colimador y notificación CCB.",
			Hypothesis:         "Desfase entre posición de motor/encoder y objetivo del Filtro B; revisar señal de origen (home/origin sensor), mecanismo de filtro y tarjeta de control CCB — pendiente de confirmación técnica en el equipo.",
			ConfirmationStatus: "pending_technical_confirmation",
			ManualReference:    func() string { _, r := manualRefForCase("FILTRO_B_ABORTO"); return r }(),
			Events:             refs,
		}
		res.Episodes = append(res.Episodes, ep)
		res.TotalLinkedEvents += len(refs)
	}

	res.TotalEpisodes = len(res.Episodes)
	res.Detected = res.TotalEpisodes > 0
	return res
}

// analyzeImageReservationCase implementa US-07: correlación 210000441 -> 200502003 -> 200109012.
func analyzeImageReservationCase(records []parser.GELogRecord, thresholds CTDiagnosticThresholds) ImageReservationAnalysis {
	res := ImageReservationAnalysis{
		Episodes: []ImageReservationEpisode{},
	}

	isAllocCode := func(code string) bool {
		return code == "210000441" || code == "200502003" || code == "200109012"
	}

	var relevant []parser.GELogRecord
	for _, r := range records {
		if isAllocCode(r.ErmesCode) {
			relevant = append(relevant, r)
		}
	}
	if len(relevant) == 0 {
		return res
	}

	// Ordenar por época ascendente (manteniendo orden de archivo en empates)
	sort.SliceStable(relevant, func(i, j int) bool {
		if relevant[i].Epoch != relevant[j].Epoch {
			return relevant[i].Epoch < relevant[j].Epoch
		}
		return relevant[i].LineStart < relevant[j].LineStart
	})

	win := int64(thresholds.ImageReservationWindowSeconds)
	var groups [][]parser.GELogRecord
	var current []parser.GELogRecord

	for _, r := range relevant {
		if len(current) == 0 {
			current = []parser.GELogRecord{r}
			continue
		}
		prev := current[len(current)-1]
		if r.Epoch > 0 && prev.Epoch > 0 && absInt64(r.Epoch-prev.Epoch) <= win {
			current = append(current, r)
		} else {
			groups = append(groups, current)
			current = []parser.GELogRecord{r}
		}
	}
	if len(current) > 0 {
		groups = append(groups, current)
	}

	for idx, grp := range groups {
		codeSet := make(map[string]struct{})
		var reqBytes *int64
		var reqImages, allocImages *int
		var examTriple, tsStart, tsEnd string

		refs := make([]IncidentEventRef, 0, len(grp))
		for _, ev := range grp {
			codeSet[ev.ErmesCode] = struct{}{}
			refs = append(refs, toIncidentEventRef(ev))

			if ev.RequestedBytes != nil && (reqBytes == nil || *ev.RequestedBytes > *reqBytes) {
				v := *ev.RequestedBytes
				reqBytes = &v
			}
			if ev.RequestedImages != nil && (reqImages == nil || *ev.RequestedImages > *reqImages) {
				v := *ev.RequestedImages
				reqImages = &v
			}
			if ev.AllocatedImages != nil && allocImages == nil {
				v := *ev.AllocatedImages
				allocImages = &v
			}
			if examTriple == "" && ev.ExamSeriesScan != "" {
				examTriple = ev.ExamSeriesScan
			}
			if ev.Timestamp != "" {
				if tsStart == "" || ev.Timestamp < tsStart {
					tsStart = ev.Timestamp
				}
				if tsEnd == "" || ev.Timestamp > tsEnd {
					tsEnd = ev.Timestamp
				}
			}
		}

		codes := orderedSubset([]string{"210000441", "200502003", "200109012"}, codeSet)
		seqComplete := len(codes) == 3

		if reqBytes != nil && *reqBytes > res.MaxRequestedBytes {
			res.MaxRequestedBytes = *reqBytes
		}
		if reqImages != nil && *reqImages > res.MaxRequestedImages {
			res.MaxRequestedImages = *reqImages
		}

		ep := ImageReservationEpisode{
			EpisodeID:          fmt.Sprintf("RESERVA-IMG-%02d", idx+1),
			TimestampStart:     tsStart,
			TimestampEnd:       tsEnd,
			ExamSeriesScan:     examTriple,
			RequestedBytes:     reqBytes,
			RequestedImages:    reqImages,
			AllocatedImages:    allocImages,
			CodesPresent:       codes,
			SequenceComplete:   seqComplete,
			Impact:             "Fallo confirmado en la reserva de espacio de imágenes: el sistema no pudo construir la solicitud de escaneo.",
			Hypothesis:         "Posible agotamiento de capacidad de almacenamiento de imágenes, fragmentación o anomalía en el gestor DMS — causa de capacidad o DMS pendiente de verificación en consola.",
			ConfirmationStatus: "pending_capacity_or_dms_check",
			ManualReference:    func() string { _, r := manualRefForCase("RESERVA_IMAGENES"); return r }(),
			Events:             refs,
		}
		res.Episodes = append(res.Episodes, ep)
		res.TotalFailedEvents += len(refs)
	}

	res.TotalEpisodes = len(res.Episodes)
	res.Detected = res.TotalEpisodes > 0
	return res
}

// analyzePDUJediCase implementa US-08: agrupación en episodios de la cascada PDU / JEDI / Rotor.
func analyzePDUJediCase(records []parser.GELogRecord, thresholds CTDiagnosticThresholds) PDUJediAnalysis {
	res := PDUJediAnalysis{
		Episodes: []PDUJediEpisode{},
	}

	cascadeOrder := []string{"260100090", "260118236", "260118238", "260118276", "260100192"}
	cascadeSet := map[string]bool{
		"260100090": true, // PDU KSS Contactor Open
		"260118236": true, // JEDI DC bus out of range (70-0501)
		"260118238": true, // JEDI Inverter Gate Power Supply error (70-0503)
		"260118276": true, // HEMIT error detected by rotor board (110-0904)
		"260100192": true, // Liquid Bearing tube rotor decelerating to stop
	}

	var relevant []parser.GELogRecord
	for _, r := range records {
		if cascadeSet[r.ErmesCode] {
			relevant = append(relevant, r)
		}
	}
	if len(relevant) == 0 {
		return res
	}

	// Ordenar por época ascendente (manteniendo orden de archivo en empates) para soportar desfases de 1-2s entre tgp y orp
	sort.SliceStable(relevant, func(i, j int) bool {
		if relevant[i].Epoch != relevant[j].Epoch {
			return relevant[i].Epoch < relevant[j].Epoch
		}
		return relevant[i].LineStart < relevant[j].LineStart
	})

	win := int64(thresholds.PDUJediWindowSeconds)
	var groups [][]parser.GELogRecord
	var current []parser.GELogRecord

	for _, r := range relevant {
		if len(current) == 0 {
			current = []parser.GELogRecord{r}
			continue
		}
		prev := current[len(current)-1]
		if r.Epoch > 0 && prev.Epoch > 0 && absInt64(r.Epoch-prev.Epoch) <= win {
			current = append(current, r)
		} else {
			groups = append(groups, current)
			current = []parser.GELogRecord{r}
		}
	}
	if len(current) > 0 {
		groups = append(groups, current)
	}

	for idx, grp := range groups {
		codeSet := make(map[string]struct{})
		var firstEpoch, lastEpoch int64
		var tsStart, tsEnd string

		refs := make([]IncidentEventRef, 0, len(grp))
		for _, ev := range grp {
			codeSet[ev.ErmesCode] = struct{}{}
			refs = append(refs, toIncidentEventRef(ev))

			if ev.Epoch > 0 {
				if firstEpoch == 0 || ev.Epoch < firstEpoch {
					firstEpoch = ev.Epoch
				}
				if ev.Epoch > lastEpoch {
					lastEpoch = ev.Epoch
				}
			}
			if ev.Timestamp != "" {
				if tsStart == "" || ev.Timestamp < tsStart {
					tsStart = ev.Timestamp
				}
				if tsEnd == "" || ev.Timestamp > tsEnd {
					tsEnd = ev.Timestamp
				}
			}
		}

		present := orderedSubset(cascadeOrder, codeSet)
		var missing []string
		for _, code := range cascadeOrder {
			if _, ok := codeSet[code]; !ok {
				missing = append(missing, code)
			}
		}
		if missing == nil {
			missing = []string{}
		}

		_, hasKSS := codeSet["260100090"]
		_, hasDCBus := codeSet["260118236"]
		_, hasGate := codeSet["260118238"]
		_, hasHEMIT := codeSet["260118276"]
		_, hasRotor := codeSet["260100192"]

		var duration int64
		if firstEpoch > 0 && lastEpoch >= firstEpoch {
			duration = lastEpoch - firstEpoch
		}

		ep := PDUJediEpisode{
			EpisodeID:          fmt.Sprintf("PDU-JEDI-%02d", idx+1),
			TimestampStart:     tsStart,
			TimestampEnd:       tsEnd,
			FirstEpoch:         firstEpoch,
			LastEpoch:          lastEpoch,
			DurationSeconds:    duration,
			CodesPresent:       present,
			MissingCodes:       missing,
			CompleteCascade:    len(present) == len(cascadeOrder),
			HasKSSOpen:         hasKSS,
			HasDCBusError:      hasDCBus,
			HasGateSupplyError: hasGate,
			HasHEMITError:      hasHEMIT,
			HasRotorStop:       hasRotor,
			Impact:             "Interrupción de potencia HVDC y desaceleración/parada protectora del rotor del tubo (cascada PDU → JEDI → Rotor).",
			Hypothesis:         "Apertura del contactor KSS seguida por caída de bus DC, fuente de compuerta, error HEMIT y parada del rotor; el origen físico/eléctrico de la apertura de KSS permanece pendiente de verificación en PDU/interlocks/acometida.",
			ConfirmationStatus: "pending_kss_origin_check",
			ManualReference:    func() string { _, r := manualRefForCase("PDU_JEDI"); return r }(),
			Events:             refs,
		}
		res.Episodes = append(res.Episodes, ep)
		res.TotalCascadeEvents += len(refs)
	}

	res.TotalEpisodes = len(res.Episodes)
	res.Detected = res.TotalEpisodes > 0
	return res
}

func buildGroupedIncidents(
	totalRecords int,
	clutch ClutchAnalysis,
	filterB FilterBAnalysis,
	imgAlloc ImageReservationAnalysis,
	pduJedi PDUJediAnalysis,
) []CTDiagnosticIncident {
	incidents := make([]CTDiagnosticIncident, 0, 6)

	// 1. US-08: PDU / JEDI (CRITICAL)
	for _, ep := range pduJedi.Episodes {
		incidents = append(incidents, CTDiagnosticIncident{
			ID:                 ep.EpisodeID,
			CaseCode:           "PDU_JEDI",
			USRef:              "US-08",
			Title:              fmt.Sprintf("Cascada PDU / JEDI — KSS abierto a parada de rotor (%d/5 códigos)", len(ep.CodesPresent)),
			AlarmCategory:      parser.AlarmCategoryCritical,
			AlarmCategoryLabel: parser.AlarmCategoryLabel(parser.AlarmCategoryCritical),
			Detected:           true,
			EpisodeCount:       1,
			RelatedEventsCount: len(ep.Events),
			PercentageOfTotal:  roundPct(len(ep.Events), totalRecords),
			TimeWindowStart:    ep.TimestampStart,
			TimeWindowEnd:      ep.TimestampEnd,
			FirstEpoch:         ep.FirstEpoch,
			LastEpoch:          ep.LastEpoch,
			Impact:             ep.Impact,
			Hypothesis:         ep.Hypothesis,
			ConfirmationStatus: ep.ConfirmationStatus,
			MethodologicalNotes: []string{
				"Agrupado como episodio único dentro de la ventana temporal PDU/JEDI; eventos de TGP y ORP/JEDI pueden diferir 1–2 s por relojes de subsistema.",
			},
			Evidence: map[string]interface{}{
				"codes_present":    ep.CodesPresent,
				"missing_codes":    ep.MissingCodes,
				"complete_cascade": ep.CompleteCascade,
				"duration_seconds": ep.DurationSeconds,
			},
			ManualRefID:     "REF-GE-PDU-JEDI",
			ManualReference: ep.ManualReference,
			RelatedEvents:   ep.Events,
		})
	}

	// 2. US-06: Filtro B / Aborto (MAJOR)
	for _, ep := range filterB.Episodes {
		notes := []string{}
		if ep.SameSecondTie {
			notes = append(notes, ep.OrderingWarning)
		}
		ev := map[string]interface{}{
			"codes_present":   ep.CodesPresent,
			"same_second_tie": ep.SameSecondTie,
		}
		if ep.MotorPosition != nil {
			ev["motor_position"] = *ep.MotorPosition
		}
		if ep.EncoderPosition != nil {
			ev["encoder_position"] = *ep.EncoderPosition
		}
		if ep.TargetPosition != nil {
			ev["target_position"] = *ep.TargetPosition
		}
		if ep.EncoderTargetDelta != nil {
			ev["encoder_target_delta"] = *ep.EncoderTargetDelta
		}

		title := "Fallo de Filtro B / Colimador con aborto de escaneo"
		if ep.ExamSeriesScan != "" {
			title = fmt.Sprintf("Fallo de Filtro B / Aborto de escaneo (%s)", ep.ExamSeriesScan)
		}
		incidents = append(incidents, CTDiagnosticIncident{
			ID:                  ep.EpisodeID,
			CaseCode:            "FILTRO_B_ABORTO",
			USRef:               "US-06",
			Title:               title,
			AlarmCategory:       parser.AlarmCategoryMajor,
			AlarmCategoryLabel:  parser.AlarmCategoryLabel(parser.AlarmCategoryMajor),
			Detected:            true,
			EpisodeCount:        1,
			RelatedEventsCount:  len(ep.Events),
			PercentageOfTotal:   roundPct(len(ep.Events), totalRecords),
			TimeWindowStart:     ep.TimestampStart,
			TimeWindowEnd:       ep.TimestampEnd,
			ExamSeriesScan:      ep.ExamSeriesScan,
			Impact:              ep.Impact,
			Hypothesis:          ep.Hypothesis,
			ConfirmationStatus:  ep.ConfirmationStatus,
			MethodologicalNotes: notes,
			Evidence:            ev,
			ManualRefID:         "REF-GE-FILTER-B",
			ManualReference:     ep.ManualReference,
			RelatedEvents:       ep.Events,
		})
	}

	// 3. US-07: Reserva de Imágenes (MAJOR — consolidado con episodio de mayor impacto + listado)
	if imgAlloc.Detected {
		firstTS := imgAlloc.Episodes[0].TimestampStart
		lastTS := imgAlloc.Episodes[len(imgAlloc.Episodes)-1].TimestampEnd
		// Seleccionar episodio con mayor bytes/imágenes solicitadas para evidencia destacada
		peak := imgAlloc.Episodes[0]
		for _, ep := range imgAlloc.Episodes[1:] {
			epBytes := int64(0)
			if ep.RequestedBytes != nil {
				epBytes = *ep.RequestedBytes
			}
			peakBytes := int64(0)
			if peak.RequestedBytes != nil {
				peakBytes = *peak.RequestedBytes
			}
			if epBytes > peakBytes {
				peak = ep
			}
		}

		ev := map[string]interface{}{
			"total_episodes":       imgAlloc.TotalEpisodes,
			"max_requested_bytes":  imgAlloc.MaxRequestedBytes,
			"max_requested_images": imgAlloc.MaxRequestedImages,
			"peak_episode_id":      peak.EpisodeID,
			"peak_timestamp":       peak.TimestampStart,
			"codes_present":        peak.CodesPresent,
		}
		if peak.AllocatedImages != nil {
			ev["peak_allocated_images"] = *peak.AllocatedImages
		}

		incidents = append(incidents, CTDiagnosticIncident{
			ID:                 "CASE-03-RESERVA-IMAGENES",
			CaseCode:           "RESERVA_IMAGENES",
			USRef:              "US-07",
			Title:              fmt.Sprintf("Fallo de Reserva de Imágenes (%d episodios correlacionados)", imgAlloc.TotalEpisodes),
			AlarmCategory:      parser.AlarmCategoryMajor,
			AlarmCategoryLabel: parser.AlarmCategoryLabel(parser.AlarmCategoryMajor),
			Detected:           true,
			EpisodeCount:       imgAlloc.TotalEpisodes,
			RelatedEventsCount: imgAlloc.TotalFailedEvents,
			PercentageOfTotal:  roundPct(imgAlloc.TotalFailedEvents, totalRecords),
			TimeWindowStart:    firstTS,
			TimeWindowEnd:      lastTS,
			ExamSeriesScan:     peak.ExamSeriesScan,
			Impact:             peak.Impact,
			Hypothesis:         peak.Hypothesis,
			ConfirmationStatus: peak.ConfirmationStatus,
			MethodologicalNotes: []string{
				"Confirmado el fallo de asignación de espacio de imagen; la causa raíz (capacidad de disco/BD vs. falla DMS) requiere verificación en consola.",
			},
			Evidence:        ev,
			ManualRefID:     "REF-GE-IMAGE-ALLOC",
			ManualReference: peak.ManualReference,
			RelatedEvents:   peak.Events,
		})
	}

	// 4. US-05: Mesa / Embrague (WARNING)
	if clutch.Detected {
		incidents = append(incidents, CTDiagnosticIncident{
			ID:                 "CASE-01-MESA-EMBRAGUE",
			CaseCode:           "MESA_EMBRAGUE",
			USRef:              "US-05",
			Title:              fmt.Sprintf("Recurrencia de avisos Mesa / Embrague (%d avisos, %.1f%% del log)", clutch.TotalClutchWarnings, clutch.PercentageOfTotal),
			AlarmCategory:      parser.AlarmCategoryWarning,
			AlarmCategoryLabel: parser.AlarmCategoryLabel(parser.AlarmCategoryWarning),
			Detected:           true,
			EpisodeCount:       1,
			RelatedEventsCount: clutch.TotalClutchWarnings,
			PercentageOfTotal:  clutch.PercentageOfTotal,
			TimeWindowStart:    clutch.FirstTimestamp,
			TimeWindowEnd:      clutch.LastTimestamp,
			Impact:             clutch.Impact,
			Hypothesis:         clutch.Hypothesis,
			ConfirmationStatus: clutch.ConfirmationStatus,
			MethodologicalNotes: []string{
				clutch.MethodologicalNote,
			},
			Evidence: map[string]interface{}{
				"code_260134640_count":  clutch.Code260134640Count,
				"code_260134642_count":  clutch.Code260134642Count,
				"total_clutch_warnings": clutch.TotalClutchWarnings,
				"percentage_of_total":   clutch.PercentageOfTotal,
				"channels_detected":     clutch.ChannelsDetected,
				"recurrent":             clutch.Recurrent,
			},
			ManualRefID:     "REF-GE-CLUTCH",
			ManualReference: clutch.ManualReference,
			RelatedEvents:   clutch.SampleEvents,
		})
	}

	return incidents
}

func orderedSubset(order []string, set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for _, code := range order {
		if _, ok := set[code]; ok {
			out = append(out, code)
		}
	}
	return out
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
