package services

import (
	"fmt"
	"sort"
	"strings"

	"mitfv2/internal/parser"
)

// OperatorStopEpisode representa un episodio de detención manual del operador (US-09).
// Correlaciona 260114056 ([STOP SCAN] en consola GSCB) + 245279 (Operator Aborted Scanning).
// Nunca se clasifica como fallo de hardware ni alarma crítica.
type OperatorStopEpisode struct {
	EpisodeID              string             `json:"episode_id"`
	TimestampStart         string             `json:"timestamp_start"`
	TimestampEnd           string             `json:"timestamp_end"`
	ExamSeriesScan         string             `json:"exam_series_scan,omitempty"`
	HasPushbutton260114056 bool               `json:"has_pushbutton_260114056"`
	HasOperatorAbort245279 bool               `json:"has_operator_abort_245279"`
	CorrelatedPair         bool               `json:"correlated_pair"`
	CodesPresent           []string           `json:"codes_present"`
	Classification         string             `json:"classification"`
	ClassificationLabel    string             `json:"classification_label"`
	Events                 []IncidentEventRef `json:"events"`
}

// CompletedStudyDuringClutch documenta un estudio prospectivo completado exitosamente (200109110)
// y cuántos avisos del embrague (260134640/260134642) ocurrieron en la ventana previa al cierre (US-09).
type CompletedStudyDuringClutch struct {
	ExamNumber               string           `json:"exam_number"`
	Protocol                 string           `json:"protocol,omitempty"`
	ScanMode                 string           `json:"scan_mode,omitempty"`
	CompletedImages          int              `json:"completed_images"`
	Timestamp                string           `json:"timestamp"`
	Epoch                    int64            `json:"epoch"`
	ClutchWarningsInWindow   int              `json:"clutch_warnings_in_window"`
	ClutchWarningsTotalInLog int              `json:"clutch_warnings_total_in_log"`
	Event                    IncidentEventRef `json:"event"`
}

// FalsePositiveControl implementa US-09 (Caso 5): Control de Falsos Positivos.
// 1) Separa paros manuales del operador (260114056 + 245279 -> OPERATOR_STOP, no fallo de hardware).
// 2) Documenta estudios completados con éxito pese a los avisos del embrague, conservando ambos hechos.
type FalsePositiveControl struct {
	Detected                              bool                         `json:"detected"`
	OperatorStopEpisodesCount             int                          `json:"operator_stop_episodes_count"`
	CorrelatedOperatorStopsCount          int                          `json:"correlated_operator_stops_count"`
	Code260114056Count                    int                          `json:"code_260114056_count"`
	Code245279Count                       int                          `json:"code_245279_count"`
	OperatorStops                         []OperatorStopEpisode        `json:"operator_stops"`
	CompletedStudiesCount                 int                          `json:"completed_studies_count"`
	CompletedStudiesWithNearbyClutchCount int                          `json:"completed_studies_with_nearby_clutch_count"`
	CompletedImagesTotal                  int                          `json:"completed_images_total"`
	CompletedStudies                      []CompletedStudyDuringClutch `json:"completed_studies"`
	BothFactsPreserved                    bool                         `json:"both_facts_preserved"`
	Summary                               string                       `json:"summary"`
	MethodologicalNote                    string                       `json:"methodological_note"`
	ManualRefID                           string                       `json:"manual_ref_id"`
	ManualReference                       string                       `json:"manual_reference"`
}

// manualRefForCase obtiene ID y cadena legible de la base de referencias GE (US-10).
func manualRefForCase(caseCode string) (string, string) {
	if ref, ok := parser.GetManualReferenceByCase(caseCode); ok {
		return ref.ID, parser.FormatManualReference(ref)
	}
	return "", parser.PrimaryGEManualDoc
}

// analyzeFalsePositivesCase implementa US-09 sobre los registros parseados de gesys_ct99.log.
func analyzeFalsePositivesCase(
	records []parser.GELogRecord,
	clutch ClutchAnalysis,
	thresholds CTDiagnosticThresholds,
) FalsePositiveControl {
	refID, refLabel := manualRefForCase("CONTROL_FALSOS_POSITIVOS")

	res := FalsePositiveControl{
		OperatorStops:      []OperatorStopEpisode{},
		CompletedStudies:   []CompletedStudyDuringClutch{},
		MethodologicalNote: "Los paros manuales [STOP SCAN] (260114056 + 245279) se clasifican como OPERATOR_STOP y nunca como falla de hardware. Asimismo, los estudios completados con éxito y los avisos recurrentes de embrague se conservan simultáneamente para evitar falsos positivos.",
		ManualRefID:        refID,
		ManualReference:    refLabel,
	}

	// =========================================================================
	// 1. Recolectar eventos STOP del operador (260114056 / 245279) y epochs de embrague
	// =========================================================================
	var stopRecords []parser.GELogRecord
	var clutchEpochs []int64

	for _, r := range records {
		switch r.ErmesCode {
		case "260114056":
			res.Code260114056Count++
			stopRecords = append(stopRecords, r)
		case "245279":
			res.Code245279Count++
			stopRecords = append(stopRecords, r)
		case "260134640", "260134642":
			if r.Epoch > 0 {
				clutchEpochs = append(clutchEpochs, r.Epoch)
			}
		}
	}

	sort.Slice(clutchEpochs, func(i, j int) bool {
		return clutchEpochs[i] < clutchEpochs[j]
	})

	// =========================================================================
	// 2. Correlacionar episodios OPERATOR_STOP (260114056 + 245279)
	// =========================================================================
	if len(stopRecords) > 0 {
		sort.SliceStable(stopRecords, func(i, j int) bool {
			if stopRecords[i].Epoch != stopRecords[j].Epoch {
				return stopRecords[i].Epoch < stopRecords[j].Epoch
			}
			return stopRecords[i].LineStart < stopRecords[j].LineStart
		})

		type stopCluster struct {
			examKey  string
			minEpoch int64
			maxEpoch int64
			events   []parser.GELogRecord
		}

		win := int64(thresholds.OperatorStopWindowSeconds)
		var clusters []*stopCluster

		for _, r := range stopRecords {
			var matched *stopCluster
			for i := len(clusters) - 1; i >= 0; i-- {
				cl := clusters[i]
				// Si ya está demasiado lejos temporalmente, no seguir hacia atrás
				if r.Epoch > 0 && cl.maxEpoch > 0 && r.Epoch-cl.maxEpoch > win {
					break
				}
				// Si ambos tienen ExamSeriesScan distinto, no mezclar escaneos diferentes
				if r.ExamSeriesScan != "" && cl.examKey != "" && r.ExamSeriesScan != cl.examKey {
					continue
				}
				if r.Epoch > 0 && cl.minEpoch > 0 && r.Epoch >= cl.minEpoch-win && r.Epoch <= cl.maxEpoch+win {
					matched = cl
					break
				}
				if r.ExamSeriesScan != "" && r.ExamSeriesScan == cl.examKey {
					matched = cl
					break
				}
			}

			if matched != nil {
				matched.events = append(matched.events, r)
				if matched.examKey == "" && r.ExamSeriesScan != "" {
					matched.examKey = r.ExamSeriesScan
				}
				if r.Epoch > 0 && (matched.minEpoch == 0 || r.Epoch < matched.minEpoch) {
					matched.minEpoch = r.Epoch
				}
				if r.Epoch > matched.maxEpoch {
					matched.maxEpoch = r.Epoch
				}
			} else {
				clusters = append(clusters, &stopCluster{
					examKey:  r.ExamSeriesScan,
					minEpoch: r.Epoch,
					maxEpoch: r.Epoch,
					events:   []parser.GELogRecord{r},
				})
			}
		}

		for idx, cl := range clusters {
			var hasPush, hasAbort bool
			codeSet := make(map[string]struct{})
			var tsStart, tsEnd string

			refs := make([]IncidentEventRef, 0, len(cl.events))
			for _, ev := range cl.events {
				codeSet[ev.ErmesCode] = struct{}{}
				refs = append(refs, toIncidentEventRef(ev))
				if ev.ErmesCode == "260114056" {
					hasPush = true
				}
				if ev.ErmesCode == "245279" {
					hasAbort = true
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

			correlated := hasPush && hasAbort
			if correlated {
				res.CorrelatedOperatorStopsCount++
			}
			label := "Acción manual del operador (evento individual, no fallo de hardware)"
			if correlated {
				label = "STOP manual del operador — pulsador GSCB + aborto confirmado (no fallo de hardware)"
			}

			res.OperatorStops = append(res.OperatorStops, OperatorStopEpisode{
				EpisodeID:              fmt.Sprintf("OP-STOP-%02d", idx+1),
				TimestampStart:         tsStart,
				TimestampEnd:           tsEnd,
				ExamSeriesScan:         cl.examKey,
				HasPushbutton260114056: hasPush,
				HasOperatorAbort245279: hasAbort,
				CorrelatedPair:         correlated,
				CodesPresent:           orderedSubset([]string{"260114056", "245279"}, codeSet),
				Classification:         "OPERATOR_STOP",
				ClassificationLabel:    label,
				Events:                 refs,
			})
		}
		res.OperatorStopEpisodesCount = len(res.OperatorStops)
	}

	// =========================================================================
	// 3. Estudios prospectivos completados con éxito (200109110) + cruce con embrague
	// =========================================================================
	winStudy := int64(thresholds.ClutchStudyWindowSeconds)
	seenStudyKey := make(map[string]bool)

	for _, r := range records {
		if r.ExamNumber == "" || r.CompletedImages == nil || *r.CompletedImages <= 0 {
			continue
		}
		msgLower := strings.ToLower(r.Message)
		isProspectiveEnd := r.ErmesCode == "200109110" ||
			strings.Contains(msgLower, "end: prospective exam") ||
			strings.Contains(msgLower, "prospective exam")
		if !isProspectiveEnd {
			continue
		}

		dedupKey := fmt.Sprintf("%s@%d@%d", r.ExamNumber, r.Epoch, *r.CompletedImages)
		if seenStudyKey[dedupKey] {
			continue
		}
		seenStudyKey[dedupKey] = true

		inWindow := 0
		if r.Epoch > 0 && len(clutchEpochs) > 0 {
			startIdx := sort.Search(len(clutchEpochs), func(i int) bool {
				return clutchEpochs[i] >= r.Epoch-winStudy
			})
			endIdx := sort.Search(len(clutchEpochs), func(i int) bool {
				return clutchEpochs[i] > r.Epoch
			})
			if endIdx > startIdx {
				inWindow = endIdx - startIdx
			}
		}

		if inWindow > 0 {
			res.CompletedStudiesWithNearbyClutchCount++
		}
		res.CompletedImagesTotal += *r.CompletedImages

		res.CompletedStudies = append(res.CompletedStudies, CompletedStudyDuringClutch{
			ExamNumber:               r.ExamNumber,
			Protocol:                 r.Protocol,
			ScanMode:                 r.ScanMode,
			CompletedImages:          *r.CompletedImages,
			Timestamp:                r.Timestamp,
			Epoch:                    r.Epoch,
			ClutchWarningsInWindow:   inWindow,
			ClutchWarningsTotalInLog: clutch.TotalClutchWarnings,
			Event:                    toIncidentEventRef(r),
		})
	}

	// Ordenar estudios completados cronológicamente (más reciente primero en pantalla? No: cronológico ascendente para trazabilidad reproducible)
	sort.SliceStable(res.CompletedStudies, func(i, j int) bool {
		if res.CompletedStudies[i].Epoch != res.CompletedStudies[j].Epoch {
			return res.CompletedStudies[i].Epoch < res.CompletedStudies[j].Epoch
		}
		return res.CompletedStudies[i].ExamNumber < res.CompletedStudies[j].ExamNumber
	})

	res.CompletedStudiesCount = len(res.CompletedStudies)
	res.BothFactsPreserved = clutch.Detected && res.CompletedStudiesCount > 0
	res.Detected = res.OperatorStopEpisodesCount > 0 || res.CompletedStudiesCount > 0

	// Construir resumen ejecutivo auditable
	parts := make([]string, 0, 3)
	if res.OperatorStopEpisodesCount > 0 {
		parts = append(parts, fmt.Sprintf(
			"Se aislaron %d episodio(s) de STOP manual del operador (%d par(es) correlacionados 260114056 + 245279) marcados como OPERATOR_STOP (no fallo de hardware).",
			res.OperatorStopEpisodesCount,
			res.CorrelatedOperatorStopsCount,
		))
	} else {
		parts = append(parts, "No se registraron episodios de STOP manual del operador (260114056/245279) en este archivo.")
	}

	if res.CompletedStudiesCount > 0 {
		if res.BothFactsPreserved {
			parts = append(parts, fmt.Sprintf(
				"Se documentaron %d estudio(s) completados con éxito (%d imágenes; %d estudio(s) con avisos de embrague en la ventana previa de %d s) coexistiendo con %d avisos de embrague — ambos hechos se conservan intactos.",
				res.CompletedStudiesCount,
				res.CompletedImagesTotal,
				res.CompletedStudiesWithNearbyClutchCount,
				thresholds.ClutchStudyWindowSeconds,
				clutch.TotalClutchWarnings,
			))
		} else {
			parts = append(parts, fmt.Sprintf(
				"Se documentaron %d estudio(s) completados con éxito (%d imágenes totales).",
				res.CompletedStudiesCount,
				res.CompletedImagesTotal,
			))
		}
	}
	res.Summary = strings.Join(parts, " ")

	return res
}

// BuildCTKnowledgeBaseMeta construye la base versionada de referencias GE y parámetros auditables (US-10).
func BuildCTKnowledgeBaseMeta(thresholds CTDiagnosticThresholds) parser.CTKnowledgeBaseMeta {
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

	return parser.CTKnowledgeBaseMeta{
		MITFVersion:        parser.MITFVersion,
		RulesetVersion:     parser.RulesetVersion,
		PrimaryManual:      parser.PrimaryGEManualDoc,
		EquipmentReference: parser.EquipmentReference,
		TimezonePolicy:     parser.TimezonePolicyNote,
		MethodologyRules: []string{
			"Conteo bruto sin deduplicación: se conserva el 100% de las ocurrencias originales; los incidentes agrupados se muestran en una sección separada (US-04).",
			"No causalidad por frecuencia: un código muy repetido (ej. avisos de embrague) no demuestra por sí solo parada clínica ni causa raíz (US-05 / US-09).",
			"Trazabilidad de fábrica intacta: Exception Class, Severity y SeverityCode originales se conservan junto a las 4 categorías normalizadas de alarma (US-03).",
			"Empate en mismo segundo: cuando dos eventos comparten segundo exacto, el orden de archivo no establece orden físico automático (US-06).",
			"Control de falsos positivos: el par 260114056 + 245279 se clasifica como OPERATOR_STOP (no fallo de hardware) y coexiste con estudios completados 200109110 (US-09).",
			"Hipótesis auditables: toda hipótesis técnica permanece marcada como pendiente de confirmación física o en consola, nunca como certeza confirmada (US-05..US-10).",
		},
		ThresholdDescriptors: []parser.ThresholdDescriptor{
			{
				Key:     "collimator_window_seconds",
				Label:   "Ventana de correlación Colimador / Filtro B",
				Value:   thresholds.CollimatorWindowSeconds,
				Unit:    "s",
				Purpose: "Vincula eventos 260133189, 260101023, 245043 y 245213 sin clave Examen/Serie/Escaneo común.",
			},
			{
				Key:     "image_reservation_window_seconds",
				Label:   "Ventana de correlación Reserva de Imágenes",
				Value:   thresholds.ImageReservationWindowSeconds,
				Unit:    "s",
				Purpose: "Agrupa la secuencia 210000441 → 200502003 → 200109012 en un único episodio auditable.",
			},
			{
				Key:     "pdu_jedi_window_seconds",
				Label:   "Ventana de cascada PDU / JEDI / Rotor",
				Value:   thresholds.PDUJediWindowSeconds,
				Unit:    "s",
				Purpose: "Correlaciona la cascada 260100090 → 260118236 → 260118238 → 260118276 → 260100192 tolerando desfase de relojes TGP/ORP.",
			},
			{
				Key:     "clutch_recurrence_min_count",
				Label:   "Umbral de recurrencia Mesa / Embrague",
				Value:   thresholds.ClutchRecurrenceMinCount,
				Unit:    "eventos",
				Purpose: "Cantidad mínima de avisos 260134640/260134642 para marcar el patrón como recurrente.",
			},
			{
				Key:     "operator_stop_window_seconds",
				Label:   "Ventana de correlación STOP del operador",
				Value:   thresholds.OperatorStopWindowSeconds,
				Unit:    "s",
				Purpose: "Correlaciona el pulsador [STOP SCAN] (260114056) con Operator Aborted Scanning (245279) como OPERATOR_STOP.",
			},
			{
				Key:     "clutch_study_window_seconds",
				Label:   "Ventana de cruce estudios completados vs. embrague",
				Value:   thresholds.ClutchStudyWindowSeconds,
				Unit:    "s",
				Purpose: "Cuenta avisos de embrague previos al cierre de cada estudio prospectivo exitoso (200109110) para validar continuidad clínica.",
			},
		},
		ManualReferences: parser.GetGEManualReferences(),
	}
}
