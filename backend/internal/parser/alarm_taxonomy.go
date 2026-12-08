package parser

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// MITFVersion identifica la versión del motor de parseo y reglas de clasificación.
const MITFVersion = RulesetVersion

// Categorías normalizadas de alarma (US-03): 4 niveles de alarma + INFO operativo.
const (
	AlarmCategoryCritical = "CRITICAL" // Crítica
	AlarmCategoryMajor    = "MAJOR"    // Mayor
	AlarmCategoryMinor    = "MINOR"    // Menor
	AlarmCategoryWarning  = "WARNING"  // Warning
	AlarmCategoryInfo     = "INFO"     // Informativo / Operacional (no es alarma)
)

// AlarmCategoryLabel traduce la categoría interna a su etiqueta en español para pantalla.
func AlarmCategoryLabel(cat string) string {
	switch strings.ToUpper(strings.TrimSpace(cat)) {
	case AlarmCategoryCritical:
		return "Crítica"
	case AlarmCategoryMajor:
		return "Mayor"
	case AlarmCategoryMinor:
		return "Menor"
	case AlarmCategoryWarning:
		return "Warning"
	default:
		return "Info"
	}
}

// AlarmCategoryCounts resume la distribución de registros en las 4 categorías de alarma + Info.
type AlarmCategoryCounts struct {
	TotalRecords  int `json:"total_records"`
	TotalAlarms   int `json:"total_alarms"`
	DistinctCodes int `json:"distinct_codes"`
	Critical      int `json:"critical"`
	Major         int `json:"major"`
	Minor         int `json:"minor"`
	Warning       int `json:"warning"`
	Info          int `json:"info"`
}

// FileTraceMeta almacena los metadatos auditables de trazabilidad del archivo fuente (US-01).
type FileTraceMeta struct {
	Filename       string `json:"filename"`
	FileSHA256     string `json:"file_sha256"`
	TotalBytes     int    `json:"total_bytes"`
	TotalLines     int    `json:"total_lines"`
	TotalRecords   int    `json:"total_records"`
	DistinctCodes  int    `json:"distinct_codes"`
	FirstTimestamp string `json:"first_timestamp,omitempty"`
	LastTimestamp  string `json:"last_timestamp,omitempty"`
	FirstEpoch     int64  `json:"first_epoch,omitempty"`
	LastEpoch      int64  `json:"last_epoch,omitempty"`
	TimezoneStatus string `json:"timezone_status"`
	MITFVersion    string `json:"mitf_version"`
}

// ComputeContentSHA256 retorna el hash SHA-256 hexadecimal en minúsculas del contenido íntegro.
func ComputeContentSHA256(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// Códigos Ermes GE conocidos clasificados explícitamente para evitar falsos positivos y garantizar exactitud.
var (
	// Códigos estrictamente informativos / estado operacional (no representan alarma).
	geInfoCodes = map[string]string{
		"260100200": "Botón operativo [START SCAN]",
		"260100201": "Botón operativo [Resume SCAN]",
		"200281001": "Actualización de estado de sesión (visScript)",
		"200109109": "Inicio de examen prospectivo",
		"200109110": "Fin de examen prospectivo",
		"210000454": "Checkpoint informativo de base de datos",
		"200600034": "Reconstrucción retrospectiva de examen",
		"245191":    "Reporte periódico de uso acumulado del tubo (mAs)",
		"244649":    "Estado informativo Smart ID",
		"244657":    "Verificación de tubo GE",
		"260111019": "Comunicaciones GUIF activas",
		"260142511": "Comunicaciones CFHC establecidas",
		"4028":      "Registro de apertura/rotación geSyslogd",
	}

	// Acciones del operador que deben conservarse como Warning operativo y nunca como falla crítica de hardware.
	geOperatorActionCodes = map[string]string{
		"260114056": "Acción del operador: pulsador [STOP SCAN] en consola (GSCB)",
		"245279":    "Acción del operador: escaneo abortado manualmente",
	}

	// Códigos de alarma Crítica (Safe State, PDU/JEDI HVDC, paro de rotor de emergencia, Slip-Ring).
	geCriticalCodes = map[string]string{
		"260100090": "PDU KSS Contactor abierto inesperadamente (HVDC)",
		"260118236": "JEDI Bus DC fuera de rango (70-0501)",
		"260118276": "Error HEMIT detectado por tarjeta de rotor (110-0904)",
		"260100192": "Paro inesperado de rotor Liquid Bearing (protección de tubo)",
		"260116316": "Caída de comunicaciones Slip-Ring (Safe State)",
	}

	// Códigos de alarma Mayor (fallo de subsistema que aborta escaneo, bloquea reserva o requiere hard reset).
	geMajorCodes = map[string]string{
		"260118238": "Error en fuente de compuerta inversor JEDI (70-0503)",
		"260133189": "Fallo de posicionamiento Colimador / Filtro B",
		"260101023": "Notificación CCB asociada a fallo de colimador",
		"245043":    "Aborto de escaneo por fallo de subsistema",
		"245213":    "Cancelación de escaneo por error del sistema",
		"210000441": "Fallo en asignación de espacio de imagen (DMS)",
		"200502003": "Sin espacio asignable para imágenes solicitadas",
		"200109012": "Fallo de reserva de imagen — no se construye solicitud de escaneo",
		"260140018": "Ejecución de HARD RESET vía conexión serial",
	}

	// Códigos de alarma Menor (errores recuperables de software/IPC/desasignación o límites Sec/Soft).
	geMinorCodes = map[string]string{
		"260142520": "Temperatura de Plenum fuera de tolerancia (Sec/Soft)",
		"260142530": "Temperatura de Plenum fuera de tolerancia (Sec/Soft)",
		"200107023": "Fallo en actualización de escaneo no reanudable (scanRx)",
		"200109100": "Fallo al construir solicitud de escaneo (UIRx)",
		"200001830": "Fallo de comunicación IPC entre procesos",
		"230020813": "Fallo de comunicación IPC (glcmgr)",
		"210000440": "Fallo en liberación de espacio de imagen (DMS)",
		"200280011": "Desconexión ecomm de proceso de interfaz",
	}

	// Códigos de Warning (avisos preventivos / recurrencia de embrague / advertencias de protocolo).
	geWarningCodes = map[string]string{
		"260134640": "Aviso de línea de embrague de mesa forward desconectada (Pri/Soft)",
		"260134642": "Aviso de línea de embrague de mesa reverse desconectada (Pri/Soft)",
		"200108054": "Advertencia de cambio de landmark de mesa",
		"200108060": "Localizador inválido para graphicRx",
		"200110027": "Scout no compatible — AutoMa deshabilitado",
	}
)

// ClassifyAlarmCategory determina la categoría de alarma en 4 niveles (Crítica, Mayor, Menor, Warning)
// o Info operativo, conservando intactos ExceptionClass, OriginalSeverity y SeverityCode.
func ClassifyAlarmCategory(rec *GELogRecord) (category string, label string, isAlarm bool, reason string) {
	code := strings.TrimSpace(rec.ErmesCode)
	excLower := strings.ToLower(strings.TrimSpace(rec.ExceptionClass))
	origSevLower := strings.ToLower(strings.TrimSpace(rec.OriginalSeverity))
	sevLower := strings.ToLower(strings.TrimSpace(rec.Severity))
	msgLower := strings.ToLower(rec.Message)
	procLower := strings.ToLower(strings.TrimSpace(rec.Process))

	// 1. Eventos específicos de Resonancia Magnética (MRI)
	if rec.ModalityTag == "MRI" {
		switch rec.MRICategory {
		case "MULTICOIL_BIAS_FAULT":
			return AlarmCategoryCritical, AlarmCategoryLabel(AlarmCategoryCritical), true, "Fallo de polarización Multicoil (Open Circuit)"
		case "PRESCAN_FAILURE":
			return AlarmCategoryMajor, AlarmCategoryLabel(AlarmCategoryMajor), true, "Fallo de módulo Prescan MRI"
		case "TABLE_INTERLOCK":
			return AlarmCategoryWarning, AlarmCategoryLabel(AlarmCategoryWarning), true, "Interlock de camilla MRI"
		case "SCAN_COUNTERS", "SYSTEM_STARTUP", "SERVICE_MODE":
			return AlarmCategoryInfo, AlarmCategoryLabel(AlarmCategoryInfo), false, "Evento operativo MRI"
		}
	}

	// 2. Códigos de acción del operador (control de falsos positivos — siempre Warning operativo)
	if r, ok := geOperatorActionCodes[code]; ok {
		return AlarmCategoryWarning, AlarmCategoryLabel(AlarmCategoryWarning), true, r
	}
	if strings.Contains(msgLower, "[stop scan]") || strings.Contains(msgLower, "operator aborted scanning") {
		return AlarmCategoryWarning, AlarmCategoryLabel(AlarmCategoryWarning), true, "Acción del operador (STOP/Aborto manual)"
	}

	// 3. Códigos explícitamente informativos / operacionales
	if r, ok := geInfoCodes[code]; ok {
		return AlarmCategoryInfo, AlarmCategoryLabel(AlarmCategoryInfo), false, r
	}
	if procLower == "svc_notepad" || strings.HasPrefix(strings.TrimSpace(rec.Message), "INFO:") ||
		strings.Contains(msgLower, "product configuration|") ||
		strings.Contains(msgLower, "tube thermal check completed successfully") {
		return AlarmCategoryInfo, AlarmCategoryLabel(AlarmCategoryInfo), false, "Registro informativo del sistema"
	}

	// 4. Reglas explícitas por código GE de alta precisión
	if r, ok := geCriticalCodes[code]; ok {
		return AlarmCategoryCritical, AlarmCategoryLabel(AlarmCategoryCritical), true, r
	}
	if r, ok := geMajorCodes[code]; ok {
		return AlarmCategoryMajor, AlarmCategoryLabel(AlarmCategoryMajor), true, r
	}
	if r, ok := geMinorCodes[code]; ok {
		return AlarmCategoryMinor, AlarmCategoryLabel(AlarmCategoryMinor), true, r
	}
	if r, ok := geWarningCodes[code]; ok {
		return AlarmCategoryWarning, AlarmCategoryLabel(AlarmCategoryWarning), true, r
	}

	// 5. Reglas basadas en Exception Class + Severity originales del bloque GE
	if excLower != "" {
		if strings.Contains(excLower, "safe state") {
			return AlarmCategoryCritical, AlarmCategoryLabel(AlarmCategoryCritical), true, "Exception Class: Safe State"
		}
		if strings.Contains(excLower, "abort") {
			if strings.Contains(origSevLower, "primary") {
				return AlarmCategoryCritical, AlarmCategoryLabel(AlarmCategoryCritical), true, "Exception Class: Abort / Primary"
			}
			return AlarmCategoryMajor, AlarmCategoryLabel(AlarmCategoryMajor), true, "Exception Class: Abort / Secondary"
		}
		if strings.Contains(origSevLower, "sec/soft") {
			return AlarmCategoryMinor, AlarmCategoryLabel(AlarmCategoryMinor), true, "Exception Class: Secondary / Sec/Soft"
		}
		if strings.Contains(origSevLower, "pri/soft") {
			// Distinguir avisos de posición/estado informativo dentro de tgp_subsys
			if strings.Contains(msgLower, "communications are up") || strings.Contains(msgLower, "communications established") ||
				strings.Contains(msgLower, "position is ") {
				return AlarmCategoryInfo, AlarmCategoryLabel(AlarmCategoryInfo), false, "Notificación de estado Pri/Soft"
			}
			return AlarmCategoryWarning, AlarmCategoryLabel(AlarmCategoryWarning), true, "Exception Class: Secondary / Pri/Soft"
		}
		if strings.Contains(origSevLower, "hard") || strings.Contains(origSevLower, "fatal") {
			return AlarmCategoryCritical, AlarmCategoryLabel(AlarmCategoryCritical), true, "Excepción de hardware (Hard/Fatal)"
		}
	}

	// 6. Reglas por palabras clave clínicas/técnicas en el mensaje
	if strings.Contains(msgLower, "emergency stop") || strings.Contains(msgLower, "fatal damage") ||
		strings.Contains(msgLower, "kss contactor") || strings.Contains(msgLower, "safe state") {
		return AlarmCategoryCritical, AlarmCategoryLabel(AlarmCategoryCritical), true, "Condición crítica de seguridad/hardware"
	}
	if strings.Contains(msgLower, "image allocation failed") || strings.Contains(msgLower, "image space allocation failed") ||
		strings.Contains(msgLower, "cannot allocate image space") || strings.Contains(msgLower, "hard reset") ||
		strings.Contains(msgLower, "calibration failed") {
		return AlarmCategoryMajor, AlarmCategoryLabel(AlarmCategoryMajor), true, "Fallo mayor de subsistema o reserva"
	}
	if strings.Contains(msgLower, "ipc failure") || strings.Contains(msgLower, "deallocation failed") ||
		strings.Contains(msgLower, "out of tolerance") || strings.Contains(msgLower, "desconexión ecomm") ||
		strings.Contains(msgLower, "failure had been detected") {
		return AlarmCategoryMinor, AlarmCategoryLabel(AlarmCategoryMinor), true, "Error menor de software/IPC/tolerancia"
	}
	if strings.Contains(msgLower, "warning") || strings.Contains(msgLower, "disconnected") ||
		strings.Contains(msgLower, "will be disabled") || strings.Contains(msgLower, "invalid for graphicrx") ||
		strings.Contains(msgLower, "warmup") && strings.Contains(msgLower, "skip") {
		return AlarmCategoryWarning, AlarmCategoryLabel(AlarmCategoryWarning), true, "Advertencia operativa del sistema"
	}

	// 7. Reglas de respaldo por SeverityCode / Severity cuando el bloque no tiene Exception Class
	switch rec.SeverityCode {
	case 3:
		return AlarmCategoryMajor, AlarmCategoryLabel(AlarmCategoryMajor), true, "Severidad GE nivel 3 (Pri/Hard)"
	case 2:
		return AlarmCategoryWarning, AlarmCategoryLabel(AlarmCategoryWarning), true, "Severidad GE nivel 2 (Pri/Soft)"
	case 4:
		// En logs legacy/sintéticos sin mensajes informativos, nivel 4 con texto "fatal" es Crítica;
		// en Revolution EVO, nivel 4 sin patrón de error crítico se clasifica como Menor o Info.
		if strings.Contains(msgLower, "fatal") || strings.Contains(msgLower, "abort") {
			return AlarmCategoryCritical, AlarmCategoryLabel(AlarmCategoryCritical), true, "Severidad GE nivel 4 (Fatal/Abort)"
		}
		if strings.Contains(msgLower, "fail") || strings.Contains(msgLower, "error") {
			return AlarmCategoryMinor, AlarmCategoryLabel(AlarmCategoryMinor), true, "Error de aplicación/host (nivel 4)"
		}
		if strings.Contains(sevLower, "fatal") && msgLower != "" &&
			!strings.HasPrefix(msgLower, "info:") && !strings.HasPrefix(msgLower, "start:") &&
			!strings.Contains(msgLower, "status update") &&
			!strings.Contains(msgLower, "end:") && !strings.Contains(msgLower, "start session") {
			return AlarmCategoryMinor, AlarmCategoryLabel(AlarmCategoryMinor), true, "Evento de host (nivel 4)"
		}
		return AlarmCategoryInfo, AlarmCategoryLabel(AlarmCategoryInfo), false, "Estado de host (nivel 4)"
	case 7:
		if strings.Contains(msgLower, "error") || strings.Contains(msgLower, "fail") {
			return AlarmCategoryMinor, AlarmCategoryLabel(AlarmCategoryMinor), true, "Evento secundario (nivel 7)"
		}
		return AlarmCategoryInfo, AlarmCategoryLabel(AlarmCategoryInfo), false, "Nota/estado del sistema (nivel 7)"
	case 1, 6:
		return AlarmCategoryInfo, AlarmCategoryLabel(AlarmCategoryInfo), false, "Evento informativo GE"
	default:
		if strings.Contains(sevLower, "fatal") {
			return AlarmCategoryCritical, AlarmCategoryLabel(AlarmCategoryCritical), true, "Severidad Fatal"
		}
		if strings.Contains(sevLower, "hard") {
			return AlarmCategoryMajor, AlarmCategoryLabel(AlarmCategoryMajor), true, "Severidad Hard"
		}
		if strings.Contains(sevLower, "soft") || strings.Contains(sevLower, "warn") {
			return AlarmCategoryWarning, AlarmCategoryLabel(AlarmCategoryWarning), true, "Severidad Soft/Warning"
		}
		return AlarmCategoryInfo, AlarmCategoryLabel(AlarmCategoryInfo), false, "Evento informativo"
	}
}

// ComputeAlarmCategoryCounts calcula los totales globales por cada una de las 4 categorías de alarma + Info.
func ComputeAlarmCategoryCounts(records []GELogRecord) AlarmCategoryCounts {
	counts := AlarmCategoryCounts{
		TotalRecords: len(records),
	}
	distinct := make(map[string]struct{})
	for _, r := range records {
		if c := strings.TrimSpace(r.ErmesCode); c != "" {
			distinct[c] = struct{}{}
		}
		cat := strings.ToUpper(strings.TrimSpace(r.AlarmCategory))
		if cat == "" {
			tmp := r
			cat, _, _, _ = ClassifyAlarmCategory(&tmp)
		}
		switch cat {
		case AlarmCategoryCritical:
			counts.Critical++
			counts.TotalAlarms++
		case AlarmCategoryMajor:
			counts.Major++
			counts.TotalAlarms++
		case AlarmCategoryMinor:
			counts.Minor++
			counts.TotalAlarms++
		case AlarmCategoryWarning:
			counts.Warning++
			counts.TotalAlarms++
		default:
			counts.Info++
		}
	}
	counts.DistinctCodes = len(distinct)
	return counts
}

// BuildFileTraceMeta construye el encabezado forense reproducible del archivo analizado (US-01).
func BuildFileTraceMeta(content string, filename string, records []GELogRecord) FileTraceMeta {
	totalLines := 0
	if len(content) > 0 {
		totalLines = strings.Count(content, "\n") + 1
	}

	distinct := make(map[string]struct{})
	var firstEpoch, lastEpoch int64
	var firstTS, lastTS string

	for _, r := range records {
		if c := strings.TrimSpace(r.ErmesCode); c != "" {
			distinct[c] = struct{}{}
		}
		if r.Epoch > 0 {
			if firstEpoch == 0 || r.Epoch < firstEpoch {
				firstEpoch = r.Epoch
				if r.Timestamp != "" {
					firstTS = r.Timestamp
				} else {
					firstTS = r.Date
				}
			}
			if r.Epoch > lastEpoch {
				lastEpoch = r.Epoch
				if r.Timestamp != "" {
					lastTS = r.Timestamp
				} else {
					lastTS = r.Date
				}
			}
		}
	}

	return FileTraceMeta{
		Filename:       filename,
		FileSHA256:     ComputeContentSHA256(content),
		TotalBytes:     len(content),
		TotalLines:     totalLines,
		TotalRecords:   len(records),
		DistinctCodes:  len(distinct),
		FirstTimestamp: firstTS,
		LastTimestamp:  lastTS,
		FirstEpoch:     firstEpoch,
		LastEpoch:      lastEpoch,
		TimezoneStatus: "unconfirmed",
		MITFVersion:    MITFVersion,
	}
}
