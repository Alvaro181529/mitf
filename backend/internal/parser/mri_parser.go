package parser

import (
	"bufio"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ============================================================================
// 1. PCFT (Power, Cooling, Fan, Temperature)
// ============================================================================

// PCFTRecord representa una medición térmica del gabinete del resonador MRI.
type PCFTRecord struct {
	DateTime       string    `json:"datetime"`
	Timestamp      time.Time `json:"timestamp"`
	Epoch          int64     `json:"epoch"`
	Temperature    int       `json:"temperature_celsius"`
	Fan            int       `json:"fan_status"`     // 1=activo, 0=detenido
	Shutdown       int       `json:"shutdown_event"` // 1=ocurrió corte por sobrecalentamiento
	Enabled        int       `json:"protection_enabled"`
	FanStopped     bool      `json:"fan_stopped"`
	ThermalWarning bool      `json:"thermal_warning"` // temp >= 29
	ThermalAlarm   bool      `json:"thermal_alarm"`   // temp >= 32
}

// PCFTSummary resume el estado térmico del gabinete de electrónica del resonador.
type PCFTSummary struct {
	CurrentTemp          int          `json:"current_temp_celsius"`
	MinTemp              int          `json:"min_temp_celsius"`
	MaxTemp              int          `json:"max_temp_celsius"`
	AvgTemp              float64      `json:"avg_temp_celsius"`
	CurrentFanStatus     string       `json:"current_fan_status"` // "ACTIVE", "STOPPED"
	FanFaultsCount       int          `json:"fan_faults_count"`
	ShutdownCount        int          `json:"shutdown_count"`
	OverallThermalStatus string       `json:"overall_thermal_status"` // "NORMAL", "WARNING", "CRITICAL"
	TotalReadings        int          `json:"total_readings"`
	LatestReadingTime    string       `json:"latest_reading_time"`
	RecentRecords        []PCFTRecord `json:"recent_records"`
	Anomalies            []PCFTRecord `json:"anomalies"`
}

// Regex para parsear líneas de pcft.log:
// Ej: "   WED AUG 05 12:29:42 2026   29    1           1"
var pcftLineRegex = regexp.MustCompile(`^\s*([A-Za-z]{3}\s+[A-Za-z]{3}\s+\d+\s+\d{2}:\d{2}:\d{2}\s+\d{4})\s+(\d+)\s+(\d+)\s*(\d*)\s*(\d+)`)

// parseMRIDateTime convierte strings como "WED AUG 05 12:29:42 2026" o "Wed Aug 5 12:29:42 2026" a time.Time.
func parseMRIDateTime(dtStr string) (time.Time, error) {
	clean := strings.TrimSpace(dtStr)
	clean = regexp.MustCompile(`\s+`).ReplaceAllString(clean, " ")

	layouts := []string{
		"Mon Jan 02 15:04:05 2006",
		"Mon Jan 2 15:04:05 2006",
		"Mon Jan _2 15:04:05 2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, clean); err == nil {
			return t, nil
		}
	}

	// Normalizar capitalización de nombres de meses en inglés si vienen en mayúsculas completas
	parts := strings.Split(clean, " ")
	if len(parts) >= 5 {
		dayName := strings.Title(strings.ToLower(parts[0]))
		monthName := strings.Title(strings.ToLower(parts[1]))
		normalized := fmt.Sprintf("%s %s %s %s %s", dayName, monthName, parts[2], parts[3], parts[4])
		for _, layout := range layouts {
			if t, err := time.Parse(layout, normalized); err == nil {
				return t, nil
			}
		}
	}

	return time.Time{}, fmt.Errorf("formato de fecha no reconocido: %s", dtStr)
}

// ParsePCFTContent procesa el texto completo de pcft.log.
func ParsePCFTContent(content string) ([]PCFTRecord, PCFTSummary) {
	var records []PCFTRecord
	var anomalies []PCFTRecord

	minT := 999
	maxT := -999
	sumT := 0

	fanFaults := 0
	shutdowns := 0

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		matches := pcftLineRegex.FindStringSubmatch(line)
		if len(matches) < 6 {
			continue
		}

		dtStr := matches[1]
		temp, _ := strconv.Atoi(matches[2])
		fan, _ := strconv.Atoi(matches[3])

		shutdown := 0
		if strings.TrimSpace(matches[4]) != "" {
			shutdown, _ = strconv.Atoi(matches[4])
		}
		enabled, _ := strconv.Atoi(matches[5])

		t, _ := parseMRIDateTime(dtStr)
		epoch := t.Unix()
		if epoch <= 0 {
			epoch = 0
		}

		rec := PCFTRecord{
			DateTime:       dtStr,
			Timestamp:      t,
			Epoch:          epoch,
			Temperature:    temp,
			Fan:            fan,
			Shutdown:       shutdown,
			Enabled:        enabled,
			FanStopped:     fan == 0,
			ThermalWarning: temp >= 29,
			ThermalAlarm:   temp >= 32,
		}

		records = append(records, rec)

		if temp < minT {
			minT = temp
		}
		if temp > maxT {
			maxT = temp
		}
		sumT += temp

		if fan == 0 {
			fanFaults++
			anomalies = append(anomalies, rec)
		}
		if shutdown == 1 {
			shutdowns++
			anomalies = append(anomalies, rec)
		} else if temp >= 29 && fan != 0 {
			anomalies = append(anomalies, rec)
		}
	}

	summary := PCFTSummary{
		TotalReadings:        len(records),
		MinTemp:              0,
		MaxTemp:              0,
		AvgTemp:              0,
		CurrentFanStatus:     "ACTIVE",
		OverallThermalStatus: "NORMAL",
		RecentRecords:        []PCFTRecord{},
		Anomalies:            anomalies,
	}

	if len(records) > 0 {
		summary.MinTemp = minT
		summary.MaxTemp = maxT
		summary.AvgTemp = math.Round((float64(sumT)/float64(len(records)))*10) / 10

		last := records[len(records)-1]
		summary.CurrentTemp = last.Temperature
		summary.LatestReadingTime = last.DateTime
		if last.Fan == 0 {
			summary.CurrentFanStatus = "STOPPED"
		} else {
			summary.CurrentFanStatus = "ACTIVE"
		}
		summary.FanFaultsCount = fanFaults
		summary.ShutdownCount = shutdowns

		// Determinar estado térmico general
		if last.Shutdown == 1 || last.Temperature >= 32 || last.Fan == 0 {
			summary.OverallThermalStatus = "CRITICAL"
		} else if last.Temperature >= 29 || fanFaults > 0 {
			summary.OverallThermalStatus = "WARNING"
		} else {
			summary.OverallThermalStatus = "NORMAL"
		}

		// Últimos 50 registros para series de gráficos
		limit := 50
		if len(records) < limit {
			summary.RecentRecords = records
		} else {
			summary.RecentRecords = records[len(records)-limit:]
		}
	}

	return records, summary
}

// ============================================================================
// 2. SCN.OUT (Scan Console Log & Prescan Values)
// ============================================================================

// MRIPrescanValues contiene los parámetros físicos de prescan de una adquisición.
type MRIPrescanValues struct {
	CenterFrequencyHz   int64     `json:"center_frequency_hz"`
	CenterFrequencyMHz  float64   `json:"center_frequency_mhz"`
	CalculatedTesla     float64   `json:"calculated_tesla"` // Estimado: Freq / 42.576 MHz
	TransmitGain        int       `json:"transmit_gain_db"`
	AnalogReceiveGain   int       `json:"analog_receive_gain_db"`
	DigitalReceiveGain  int       `json:"digital_receive_gain_db"`
	XShim               int       `json:"x_shim"`
	YShim               int       `json:"y_shim"`
	ZShim               int       `json:"z_shim"`
	ReceiverNoiseStdDev []float64 `json:"receiver_noise_std_dev"`
	AvgNoiseStdDev      float64   `json:"avg_noise_std_dev"`
}

// MRIScanEvent representa un evento o secuencia ejecutada en el resonador.
type MRIScanEvent struct {
	Timestamp      string           `json:"timestamp"`
	Date           string           `json:"date"`
	EventType      string           `json:"event_type"` // "NEW_PATIENT", "LOAD_PROTOCOL", "PSD_SELECT", "PRESCAN", "SCAN_START", "SCAN_STOP", "END_EXAM"
	ProtocolName   string           `json:"protocol_name,omitempty"`
	AnatomicalSite string           `json:"anatomical_site,omitempty"`
	PSDName        string           `json:"psd_name,omitempty"` // FGRE, FSE, fse-xl, frfseopt, etc.
	CoilName       string           `json:"coil_name,omitempty"`
	CoilCode       string           `json:"coil_code,omitempty"`
	Prescan        MRIPrescanValues `json:"prescan,omitempty"`
	SequenceNumber int              `json:"sequence_number,omitempty"`
	ScannedImages  int              `json:"scanned_images,omitempty"`
	ReconnedImages int              `json:"reconned_images,omitempty"`
	Status         int              `json:"status,omitempty"` // 0=OK
	Message        string           `json:"message,omitempty"`
}

// MRISessionSummary contiene las estadísticas operativas extraídas de scn.out.
type MRISessionSummary struct {
	TotalPatientsExamined int              `json:"total_patients_examined"`
	TotalProtocolsLoaded  int              `json:"total_protocols_loaded"`
	TotalScansExecuted    int              `json:"total_scans_executed"`
	SuccessfulScans       int              `json:"successful_scans"`
	FailedScans           int              `json:"failed_scans"`
	LastPrescan           MRIPrescanValues `json:"last_prescan"`
	ActivePSD             string           `json:"active_psd"`
	ActiveCoil            string           `json:"active_coil"`
	RecentEvents          []MRIScanEvent   `json:"recent_events"`
}

// ParseScnOutContent procesa el contenido de scn.out (o scn.out.N).
func ParseScnOutContent(content string) ([]MRIScanEvent, MRISessionSummary) {
	var events []MRIScanEvent
	currentDate := ""

	var lastPrescan MRIPrescanValues
	activePSD := ""
	activeCoil := ""
	patientsCount := 0
	protocolsCount := 0
	scansCount := 0
	successfulScans := 0
	failedScans := 0

	dateLineRegex := regexp.MustCompile(`^[A-Za-z]{3}\s+[A-Za-z]{3}\s+\d+\s+\d{4}`)
	timeEventRegex := regexp.MustCompile(`^(\d{2}:\d{2}:\d{2}\.\d{3})\s+(.*)$`)

	tempNoiseValues := []float64{}
	currentPrescan := MRIPrescanValues{}

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if dateLineRegex.MatchString(trimmed) {
			currentDate = trimmed
			continue
		}

		tMatches := timeEventRegex.FindStringSubmatch(line)
		if len(tMatches) < 3 {
			continue
		}

		eventTime := tMatches[1]
		msg := strings.TrimSpace(tMatches[2])

		// 1. Nuevo Paciente
		if strings.Contains(msg, "...operator did [New Patient]") {
			patientsCount++
			events = append(events, MRIScanEvent{
				Timestamp: eventTime,
				Date:      currentDate,
				EventType: "NEW_PATIENT",
				Message:   "Inicio de sesión nuevo paciente",
			})
			continue
		}

		// 2. Carga de Protocolo
		if strings.Contains(msg, "Protocol Selected is") {
			protocolsCount++
			protoPath := strings.TrimSpace(strings.TrimPrefix(msg, "Protocol Selected is"))
			parts := strings.Split(strings.Trim(protoPath, "/"), "/")
			site := ""
			pName := protoPath
			if len(parts) >= 2 {
				site = parts[1]
				pName = parts[len(parts)-1]
			}
			events = append(events, MRIScanEvent{
				Timestamp:      eventTime,
				Date:           currentDate,
				EventType:      "LOAD_PROTOCOL",
				ProtocolName:   pName,
				AnatomicalSite: site,
				Message:        protoPath,
			})
			continue
		}

		// 3. Secuencia PSD
		if strings.Contains(msg, "MsaScanMgr::newCurrent: psd name = '") {
			re := regexp.MustCompile(`psd name = '([^']+)'`)
			if m := re.FindStringSubmatch(msg); len(m) > 1 {
				activePSD = m[1]
				events = append(events, MRIScanEvent{
					Timestamp: eventTime,
					Date:      currentDate,
					EventType: "PSD_SELECT",
					PSDName:   activePSD,
					Message:   fmt.Sprintf("Secuencia activa seleccionada: %s", activePSD),
				})
			}
			continue
		}

		// 4. Bobina seleccionada
		if strings.Contains(msg, "operator selected '") && strings.Contains(msg, "Coil dialog box") {
			re := regexp.MustCompile(`operator selected '([^']+)'`)
			if m := re.FindStringSubmatch(msg); len(m) > 1 {
				activeCoil = m[1]
				events = append(events, MRIScanEvent{
					Timestamp: eventTime,
					Date:      currentDate,
					EventType: "COIL_SELECT",
					CoilName:  activeCoil,
					Message:   fmt.Sprintf("Bobina seleccionada: %s", activeCoil),
				})
			}
			continue
		}
		if strings.Contains(msg, "Rxd Coil:") {
			re := regexp.MustCompile(`Rxd Coil:\s*(\S+)\s+has Coil Code:\s*(\S+)`)
			if m := re.FindStringSubmatch(msg); len(m) > 2 {
				activeCoil = m[1]
				events = append(events, MRIScanEvent{
					Timestamp: eventTime,
					Date:      currentDate,
					EventType: "COIL_SELECT",
					CoilName:  m[1],
					CoilCode:  m[2],
					Message:   fmt.Sprintf("Bobina identificada: %s (%s)", m[1], m[2]),
				})
			}
			continue
		}

		// 5. Prescan Real (corba_lxprescaninfo)
		if strings.Contains(msg, "corba_lxprescaninfo.centerFrequency =") {
			parts := strings.Split(msg, "=")
			if len(parts) > 1 {
				freq, _ := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
				currentPrescan.CenterFrequencyHz = freq
				currentPrescan.CenterFrequencyMHz = math.Round((float64(freq)/1000000.0)*1000) / 1000
				// Relación giromagnética 1H ~ 42.576 MHz/T
				currentPrescan.CalculatedTesla = math.Round((currentPrescan.CenterFrequencyMHz/42.576)*100) / 100
			}
		}
		if strings.Contains(msg, "corba_lxprescaninfo.transmitGain =") {
			parts := strings.Split(msg, "=")
			if len(parts) > 1 {
				tg, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
				currentPrescan.TransmitGain = tg
			}
		}
		if strings.Contains(msg, "corba_lxprescaninfo.analogReceiveGain =") {
			parts := strings.Split(msg, "=")
			if len(parts) > 1 {
				arg, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
				currentPrescan.AnalogReceiveGain = arg
			}
		}
		if strings.Contains(msg, "corba_lxprescaninfo.digitalReceiveGain =") {
			parts := strings.Split(msg, "=")
			if len(parts) > 1 {
				drg, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
				currentPrescan.DigitalReceiveGain = drg
			}
		}
		if strings.Contains(msg, "corba_lxprescaninfo.xShim =") {
			parts := strings.Split(msg, "=")
			if len(parts) > 1 {
				xs, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
				currentPrescan.XShim = xs
			}
		}
		if strings.Contains(msg, "corba_lxprescaninfo.yShim =") {
			parts := strings.Split(msg, "=")
			if len(parts) > 1 {
				ys, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
				currentPrescan.YShim = ys
			}
		}
		if strings.Contains(msg, "corba_lxprescaninfo.zShim =") {
			parts := strings.Split(msg, "=")
			if len(parts) > 1 {
				zs, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
				currentPrescan.ZShim = zs
			}
		}
		if strings.Contains(msg, "corba_lxprescaninfo.receiverNoiseStdDev =") {
			parts := strings.Split(msg, "=")
			if len(parts) > 1 {
				nv, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
				if err == nil {
					tempNoiseValues = append(tempNoiseValues, math.Round(nv*1000)/1000)
				}
			}
		}

		// 6. Fin de Prescan / Valores Listos
		if strings.Contains(msg, "Got scanStopped(") || strings.Contains(msg, "...operator did [Scan]") {
			if currentPrescan.CenterFrequencyHz > 0 {
				if len(tempNoiseValues) > 0 {
					currentPrescan.ReceiverNoiseStdDev = tempNoiseValues
					var sumN float64
					for _, v := range tempNoiseValues {
						sumN += v
					}
					currentPrescan.AvgNoiseStdDev = math.Round((sumN/float64(len(tempNoiseValues)))*1000) / 1000
				}
				lastPrescan = currentPrescan
				events = append(events, MRIScanEvent{
					Timestamp: eventTime,
					Date:      currentDate,
					EventType: "PRESCAN",
					Prescan:   currentPrescan,
					PSDName:   activePSD,
					CoilName:  activeCoil,
					Message:   fmt.Sprintf("Prescan: %.3f MHz (%.2f T), TG=%d dB, RG(A/D)=%d/%d dB", currentPrescan.CenterFrequencyMHz, currentPrescan.CalculatedTesla, currentPrescan.TransmitGain, currentPrescan.AnalogReceiveGain, currentPrescan.DigitalReceiveGain),
				})
				// Limpiar para el siguiente
				tempNoiseValues = []float64{}
				currentPrescan = MRIPrescanValues{}
			}
		}

		// 7. Fin de Adquisición (scanStopped)
		if strings.Contains(msg, "Got scanStopped(") {
			scansCount++
			re := regexp.MustCompile(`Got scanStopped\((\d+)\)\s+stat=(\d+)`)
			seq := 0
			stat := 0
			if m := re.FindStringSubmatch(msg); len(m) > 2 {
				seq, _ = strconv.Atoi(m[1])
				stat, _ = strconv.Atoi(m[2])
			}

			events = append(events, MRIScanEvent{
				Timestamp:      eventTime,
				Date:           currentDate,
				EventType:      "SCAN_STOP",
				SequenceNumber: seq,
				Status:         stat,
				PSDName:        activePSD,
				CoilName:       activeCoil,
				Message:        fmt.Sprintf("Secuencia %d finalizada con stat=%d", seq, stat),
			})
			continue
		}

		// 8. Conteo de imágenes adquiridas y reconstruidas
		if strings.Contains(msg, "LxMx: seqList is not empty.") {
			re := regexp.MustCompile(`scaned:(\d+),\s*reconed:(\d+)`)
			if m := re.FindStringSubmatch(msg); len(m) > 2 {
				sc, _ := strconv.Atoi(m[1])
				rc, _ := strconv.Atoi(m[2])
				if len(events) > 0 && events[len(events)-1].EventType == "SCAN_STOP" {
					events[len(events)-1].ScannedImages = sc
					events[len(events)-1].ReconnedImages = rc
				}
			}
			continue
		}

		// 9. Estadísticas finales de sesión
		if strings.Contains(msg, "No of Successful Scan =") {
			re := regexp.MustCompile(`No of Successful Scan =\s*(\d+)\s*,\s*No of Failed Scan =\s*(\d+)`)
			if m := re.FindStringSubmatch(msg); len(m) > 2 {
				s, _ := strconv.Atoi(m[1])
				f, _ := strconv.Atoi(m[2])
				successfulScans += s
				failedScans += f
			}
			continue
		}

		// 10. Fin de examen
		if strings.Contains(msg, "...operator did [End Exam ]") {
			events = append(events, MRIScanEvent{
				Timestamp: eventTime,
				Date:      currentDate,
				EventType: "END_EXAM",
				Message:   "Fin del examen",
			})
			continue
		}
	}

	// Si no se capturaron contadores explícitos de fin de sesión, calcular desde scansCount
	if successfulScans == 0 && scansCount > 0 {
		successfulScans = scansCount
	}

	summary := MRISessionSummary{
		TotalPatientsExamined: patientsCount,
		TotalProtocolsLoaded:  protocolsCount,
		TotalScansExecuted:    scansCount,
		SuccessfulScans:       successfulScans,
		FailedScans:           failedScans,
		LastPrescan:           lastPrescan,
		ActivePSD:             activePSD,
		ActiveCoil:            activeCoil,
		RecentEvents:          []MRIScanEvent{},
	}

	limit := 100
	if len(events) <= limit {
		summary.RecentEvents = events
	} else {
		summary.RecentEvents = events[len(events)-limit:]
	}

	return events, summary
}

// ============================================================================
// 3. PSD_SYSERR (Pulse Sequence EPIC Error Log)
// ============================================================================

// PSDSyserrRecord representa un error de compilación o ejecución en el generador de pulsos EPIC.
type PSDSyserrRecord struct {
	Timestamp       string `json:"timestamp"`
	Epoch           int64  `json:"epoch"`
	FSERelease      string `json:"fse_release"`
	CompilerVersion string `json:"compiler_version"`
	SourceFile      string `json:"source_file"`
	LineNumber      int    `json:"line_number"`
	ErrorCode       int    `json:"error_code"`
	VariableName    string `json:"variable_name"` // pigeosrot, IRinCFH, cfh_slquant, etc.
	Message         string `json:"message"`
	ClinicalImpact  string `json:"clinical_impact"`
}

// PSDSyserrSummary resume la incidencia de errores de secuencias EPIC.
type PSDSyserrSummary struct {
	TotalErrors       int               `json:"total_errors"`
	UniqueVariables   int               `json:"unique_variables"`
	TopFailingCVs     map[string]int    `json:"top_failing_cvs"`
	CriticalImpactCVs []string          `json:"critical_impact_cvs"`
	RecentErrors      []PSDSyserrRecord `json:"recent_errors"`
}

// getClinicalImpactForCV asocia la variable de control (CV) con su impacto clínico documentado.
func getClinicalImpactForCV(cv string) string {
	switch cv {
	case "pigeosrot":
		return "Rotación de geometría de imagen — afecta adquisiciones oblicuas y reconstrucción multiplanar"
	case "IRinCFH":
		return "Inversión-Recuperación en Combined Frame Header — afecta secuencias IR críticas (FLAIR, STIR)"
	case "cfh_slquant":
		return "Cantidad de cortes en CFH — afecta empaquetamiento de imágenes multicorte"
	case "cfh_each":
		return "CFH por cada corte individual — riesgo de pérdida de metadatos DICOM por corte"
	case "fseps2_iter", "fseps_rcvr":
		return "EPI Factor-Shift — afecta secuencias de difusión DWI y neuroimagen funcional"
	default:
		return "Variable de control de secuencia no encontrada en el firmware 12M5"
	}
}

// ParsePSDSyserrContent procesa psd_syserr.log (errores en bloques de 4 líneas).
func ParsePSDSyserrContent(content string) ([]PSDSyserrRecord, PSDSyserrSummary) {
	var records []PSDSyserrRecord
	cvCounts := make(map[string]int)

	lines := strings.Split(content, "\n")
	i := 0
	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "EPIC ERROR LOG") || strings.HasPrefix(line, "Previous messages") {
			i++
			continue
		}

		// Detectar timestamp: ej: "Wed Aug  5 12:29:42 2026"
		t, err := parseMRIDateTime(line)
		if err == nil && i+3 < len(lines) {
			line2 := strings.TrimSpace(lines[i+1]) // "FSE: 12M5 Release, Compiler v3.2a"
			line3 := strings.TrimSpace(lines[i+2]) // "file ../epic_get.c line 747"
			line4 := strings.TrimSpace(lines[i+3]) // "ERROR 2217472: IRinCFH: CV not found"

			fseRelease := ""
			compiler := ""
			reFSE := regexp.MustCompile(`FSE:\s*(\S+)\s+Release,\s+Compiler\s+(\S+)`)
			if m := reFSE.FindStringSubmatch(line2); len(m) > 2 {
				fseRelease = m[1]
				compiler = m[2]
			}

			srcFile := ""
			lineNum := 0
			reSrc := regexp.MustCompile(`file\s+(\S+)\s+line\s+(\d+)`)
			if m := reSrc.FindStringSubmatch(line3); len(m) > 2 {
				srcFile = m[1]
				lineNum, _ = strconv.Atoi(m[2])
			}

			errCode := 0
			varName := ""
			msg := ""
			reErr := regexp.MustCompile(`ERROR\s+(\d+):\s*([^:]+):\s*(.*)`)
			if m := reErr.FindStringSubmatch(line4); len(m) > 3 {
				errCode, _ = strconv.Atoi(m[1])
				varName = strings.TrimSpace(m[2])
				msg = strings.TrimSpace(m[3])
			} else {
				reErrAlt := regexp.MustCompile(`ERROR\s+(\d+):\s*(.*)`)
				if m := reErrAlt.FindStringSubmatch(line4); len(m) > 2 {
					errCode, _ = strconv.Atoi(m[1])
					msg = strings.TrimSpace(m[2])
				}
			}

			if varName != "" {
				cvCounts[varName]++
			}

			rec := PSDSyserrRecord{
				Timestamp:       line,
				Epoch:           t.Unix(),
				FSERelease:      fseRelease,
				CompilerVersion: compiler,
				SourceFile:      srcFile,
				LineNumber:      lineNum,
				ErrorCode:       errCode,
				VariableName:    varName,
				Message:         msg,
				ClinicalImpact:  getClinicalImpactForCV(varName),
			}
			records = append(records, rec)
			i += 4
			continue
		}
		i++
	}

	criticalCVs := []string{}
	for cv := range cvCounts {
		if cv == "pigeosrot" || cv == "IRinCFH" || cv == "fseps2_iter" {
			criticalCVs = append(criticalCVs, cv)
		}
	}

	summary := PSDSyserrSummary{
		TotalErrors:       len(records),
		UniqueVariables:   len(cvCounts),
		TopFailingCVs:     cvCounts,
		CriticalImpactCVs: criticalCVs,
		RecentErrors:      []PSDSyserrRecord{},
	}

	limit := 100
	if len(records) <= limit {
		summary.RecentErrors = records
	} else {
		summary.RecentErrors = records[len(records)-limit:]
	}

	return records, summary
}

// ============================================================================
// 4. COILID (RF Coils Connection & Identification Log)
// ============================================================================

// MRICoilEvent representa un evento de conexión, desconexión o validación de bobina.
type MRICoilEvent struct {
	DateTime    string    `json:"datetime"`
	Timestamp   time.Time `json:"timestamp"`
	Epoch       int64     `json:"epoch"`
	Connector   string    `json:"connector"` // TOP, BOTTOM, A, B
	Status      string    `json:"status"`    // OUT, IN, ID, VALID
	BTE         string    `json:"bte,omitempty"`
	BTESerialID string    `json:"bte_serial_id,omitempty"`
	CoilID      string    `json:"coil_id,omitempty"`
	CoilModel   string    `json:"coil_model,omitempty"`
	IsValidated bool      `json:"is_validated"`
	IsConnected bool      `json:"is_connected"`
}

// MRICoilsSummary resume las bobinas conectadas y la salud de los conectores.
type MRICoilsSummary struct {
	ActiveCoilsByPort map[string]string `json:"active_coils_by_port"` // Port -> Model/Serial
	TotalEvents       int               `json:"total_events"`
	ValidationsCount  int               `json:"validations_count"`
	FaultsDetected    []string          `json:"faults_detected"`
	RecentEvents      []MRICoilEvent    `json:"recent_events"`
}

// identifyCoilModel infiere el nombre comercial de la bobina según su serial o hash.
func identifyCoilModel(serial string) string {
	switch strings.ToLower(serial) {
	case "2700000013069b0f":
		return "8-Channel Neurovascular/Spine Array (8CTL456)"
	default:
		if strings.HasPrefix(serial, "27") {
			return "GE Multichannel Phased Array Coil"
		}
		return "Standard Diagnostic Coil"
	}
}

// ParseCoilIDContent procesa el log coilid.log.
func ParseCoilIDContent(content string) ([]MRICoilEvent, MRICoilsSummary) {
	var events []MRICoilEvent
	activeByPort := make(map[string]string)
	portStatus := make(map[string]string)

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "Date/Time") {
			continue
		}

		// Regex: DATE_TIME (24-25 chars) + CONNECTOR + STATUS + [BTE SERIAL COILID]
		// Ej: " TUE APR 28 18:57:24 2026  BOTTOM    ID      NA  2700000013069b0f sgoghekdcn4imqo9qthpjpkk9t0skpng"
		parts := strings.Fields(trimmed)
		if len(parts) < 6 {
			continue
		}

		dtStr := fmt.Sprintf("%s %s %s %s %s", parts[0], parts[1], parts[2], parts[3], parts[4])
		connector := parts[5]
		status := ""
		if len(parts) >= 7 {
			status = parts[6]
		}

		bte := ""
		serial := ""
		coilID := ""

		if status == "ID" && len(parts) >= 10 {
			bte = parts[7]
			serial = parts[8]
			coilID = parts[9]
		}

		t, _ := parseMRIDateTime(dtStr)
		epoch := t.Unix()
		if epoch <= 0 {
			epoch = 0
		}

		model := ""
		if serial != "" {
			model = identifyCoilModel(serial)
		}

		ev := MRICoilEvent{
			DateTime:    dtStr,
			Timestamp:   t,
			Epoch:       epoch,
			Connector:   connector,
			Status:      status,
			BTE:         bte,
			BTESerialID: serial,
			CoilID:      coilID,
			CoilModel:   model,
			IsValidated: status == "VALID",
			IsConnected: status == "IN" || status == "ID" || status == "VALID",
		}

		events = append(events, ev)
		portStatus[connector] = status

		if status == "VALID" {
			if model != "" {
				activeByPort[connector] = model
			} else {
				activeByPort[connector] = "Bobina Conectada (VALID)"
			}
		} else if status == "OUT" {
			delete(activeByPort, connector)
		}
	}

	validations := 0
	faults := []string{}
	for p, st := range portStatus {
		if st == "IN" {
			faults = append(faults, fmt.Sprintf("Puerto %s: Bobina detectada físicamente pero no validada (posible pin sucio o chip defectuoso)", p))
		}
	}

	for _, e := range events {
		if e.IsValidated {
			validations++
		}
	}

	summary := MRICoilsSummary{
		ActiveCoilsByPort: activeByPort,
		TotalEvents:       len(events),
		ValidationsCount:  validations,
		FaultsDetected:    faults,
		RecentEvents:      []MRICoilEvent{},
	}

	limit := 50
	if len(events) <= limit {
		summary.RecentEvents = events
	} else {
		summary.RecentEvents = events[len(events)-limit:]
	}

	return events, summary
}

// ============================================================================
// 5. TNS (Scanner Noise Monitor & Faraday Cage RF Shielding)
// ============================================================================

// MRINoiseRecord representa un barrido de ruido por los 8 canales de RF.
type MRINoiseRecord struct {
	DateTime          string    `json:"datetime"`
	Timestamp         time.Time `json:"timestamp"`
	Event             string    `json:"event"` // "After Reset", "Scan Start", "Scan Stop"
	Thresholds        []string  `json:"thresholds"`
	Counters          []string  `json:"counters"`
	Differences       []string  `json:"differences"`
	HasRFInterference bool      `json:"has_rf_interference"`
}

// MRINoiseSummary resume la integridad de apantallamiento de RF (Jaula de Faraday).
type MRINoiseSummary struct {
	TotalChecks          int              `json:"total_checks"`
	RFInterferenceCount  int              `json:"rf_interference_count"`
	FaradayCageShielding string           `json:"faraday_cage_shielding"` // "INTEGRITY_VERIFIED", "LEAK_DETECTED"
	RecentRecords        []MRINoiseRecord `json:"recent_records"`
}

// ParseTNSContent procesa tns.log.
func ParseTNSContent(content string) ([]MRINoiseRecord, MRINoiseSummary) {
	var records []MRINoiseRecord
	interferenceCount := 0

	lines := strings.Split(content, "\n")
	i := 0
	headerRegex := regexp.MustCompile(`^([A-Za-z]{3}\s+[A-Za-z]{3}\s+\d+\s+\d{2}:\d{2}:\d{2}\s+\d{4}):\s*(.*):$`)

	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		m := headerRegex.FindStringSubmatch(line)
		if len(m) > 2 && i+3 < len(lines) {
			dtStr := m[1]
			evName := m[2]

			lineThresh := strings.TrimSpace(lines[i+1])
			lineCount := strings.TrimSpace(lines[i+2])
			lineDiff := strings.TrimSpace(lines[i+3])

			threshFields := strings.Fields(strings.TrimPrefix(lineThresh, "Thresholds:"))
			countFields := strings.Fields(strings.TrimPrefix(lineCount, "Counters:"))
			diffFields := strings.Fields(strings.TrimPrefix(lineDiff, "Difference:"))

			hasInterference := false
			for _, d := range diffFields {
				if d != "0x0000" && d != "0x0" && d != "0" {
					hasInterference = true
					break
				}
			}

			if hasInterference {
				interferenceCount++
			}

			t, _ := parseMRIDateTime(dtStr)
			rec := MRINoiseRecord{
				DateTime:          dtStr,
				Timestamp:         t,
				Event:             evName,
				Thresholds:        threshFields,
				Counters:          countFields,
				Differences:       diffFields,
				HasRFInterference: hasInterference,
			}
			records = append(records, rec)
			i += 4
			continue
		}
		i++
	}

	shielding := "INTEGRITY_VERIFIED"
	if interferenceCount > 0 {
		shielding = "LEAK_DETECTED"
	}

	summary := MRINoiseSummary{
		TotalChecks:          len(records),
		RFInterferenceCount:  interferenceCount,
		FaradayCageShielding: shielding,
		RecentRecords:        records,
	}

	return records, summary
}

// ============================================================================
// 6. REMOTE_ACCESS (Auditoría de Servicio Técnico)
// ============================================================================

// MRIRemoteAccessRecord representa la ejecución de una herramienta de servicio técnico en el MRI.
type MRIRemoteAccessRecord struct {
	DateTime        string `json:"datetime"`
	Display         string `json:"display"`
	ClientIP        string `json:"client_ip"`
	RequestCommand  string `json:"request_command"`
	ToolCategory    string `json:"tool_category"`
	ToolDescription string `json:"tool_description"`
}

// describeMRIServiceTool interpreta el comando ejecutado por el técnico.
func describeMRIServiceTool(cmd string) (string, string) {
	switch {
	case strings.Contains(cmd, "mrt_dqacal"):
		return "DAILY_QA", "Daily QA Calibration — Calibración y verificación diaria de calidad de imagen"
	case strings.Contains(cmd, "run_multicoil_QA"):
		return "COIL_QA", "QA de Bobinas Multicanal — Prueba de relación señal/ruido (SNR) y acoplamiento"
	case strings.Contains(cmd, "mrt_nema"):
		return "NEMA_PERFORMANCE", "Test de Rendimiento Estándar NEMA — Evaluación física de gradientes y RF"
	case strings.Contains(cmd, "mount_service_cd"):
		return "SERVICE_MEDIA", "Montaje de Medio/CD de Servicio para diagnóstico o parches"
	case strings.Contains(cmd, "umount_service_cd"):
		return "SERVICE_MEDIA", "Desmontaje de Medio/CD de Servicio"
	case strings.Contains(cmd, "installTool FE_MODE"):
		return "FIELD_ENGINEERING", "Instalación/Actualización de software en modo Field Engineering"
	case strings.Contains(cmd, "webCfgEditor"):
		return "CONFIG_EDITOR", "Editor de configuración de hardware y subsistemas web"
	default:
		return "SYSTEM_TOOL", "Herramienta de diagnóstico de ingeniería del resonador"
	}
}

// ParseRemoteAccessContent procesa remote_access.log.
func ParseRemoteAccessContent(content string) []MRIRemoteAccessRecord {
	var records []MRIRemoteAccessRecord
	scanner := bufio.NewScanner(strings.NewReader(content))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Formato: DIA MES D HH:MM:SS YYYY Display:IP:PANTALLA Request:COMANDO
		parts := strings.Split(line, "Display:")
		if len(parts) < 2 {
			continue
		}

		dtStr := strings.TrimSpace(parts[0])
		rest := parts[1]

		dispParts := strings.Split(rest, "Request:")
		display := ""
		ip := "127.0.0.1"
		request := ""

		if len(dispParts) >= 2 {
			display = strings.TrimSpace(dispParts[0])
			request = strings.TrimSpace(dispParts[1])
			if colIdx := strings.Index(display, ":"); colIdx != -1 {
				ip = display[:colIdx]
			}
		}

		cat, desc := describeMRIServiceTool(request)

		records = append(records, MRIRemoteAccessRecord{
			DateTime:        dtStr,
			Display:         display,
			ClientIP:        ip,
			RequestCommand:  request,
			ToolCategory:    cat,
			ToolDescription: desc,
		})
	}

	return records
}

// ============================================================================
// 7. IMS.state.log (Image Management & Storage Pool)
// ============================================================================

// MRIImageSeriesRecord representa una serie de imágenes en el pool de almacenamiento del resonador.
type MRIImageSeriesRecord struct {
	DateTime    string `json:"datetime"`
	ExamNum     int    `json:"exam_num"`
	SerieNum    int    `json:"serie_num"`
	InstanceNum int    `json:"instance_num"`
	Frames      int    `json:"frames_count"`
	FrameSize   int    `json:"frame_size_bytes"`
	TotalBytes  int64  `json:"total_bytes"`
	StoragePool string `json:"storage_pool"`
}

// ParseIMSStateContent procesa IMS.state.log.
func ParseIMSStateContent(content string) []MRIImageSeriesRecord {
	var records []MRIImageSeriesRecord
	blocks := strings.Split(content, "====================================================")

	for _, block := range blocks {
		trimmed := strings.TrimSpace(block)
		if trimmed == "" {
			continue
		}

		lines := strings.Split(trimmed, "\n")
		if len(lines) < 3 {
			continue
		}

		dtStr := strings.TrimSpace(lines[0])
		// Buscar línea numérica con exam, serie, etc.
		for _, l := range lines[1:] {
			f := strings.Fields(strings.TrimSpace(l))
			if len(f) >= 5 && strings.Contains(l, "/") {
				// Línea del pool: /export/home1/sdc_image_pool/reserved/... 1 985312 12016 1 82
				poolPath := f[0]
				totBytes, _ := strconv.ParseInt(f[2], 10, 64)
				frameSize, _ := strconv.Atoi(f[3])
				frames, _ := strconv.Atoi(f[len(f)-1])

				records = append(records, MRIImageSeriesRecord{
					DateTime:    dtStr,
					Frames:      frames,
					FrameSize:   frameSize,
					TotalBytes:  totBytes,
					StoragePool: poolPath,
				})
			}
		}
	}

	return records
}


// ============================================================================
// 8. AutoTable (Mesa del Paciente MRI - AutoTable.log)
// ============================================================================

// AutoTableRecord representa un cambio de estado en la mesa del paciente del resonador.
type AutoTableRecord struct {
	RawLine          string    `json:"raw_line"`
	DateCode         string    `json:"date_code"`
	DateTime         string    `json:"datetime"`
	Timestamp        time.Time `json:"timestamp"`
	Epoch            int64     `json:"epoch"`
	Status           string    `json:"status"` // "ON" u "OFF"
	DurationPrevious string    `json:"duration_previous,omitempty"`
}

// AutoTableSummary consolida la telemetría e historial de la mesa del paciente.
type AutoTableSummary struct {
	SiteName            string            `json:"site_name"`
	CurrentStatus       string            `json:"current_status"` // "ON", "OFF", "UNKNOWN"
	LastEventTime       string            `json:"last_event_time"`
	LastTimestamp       *time.Time        `json:"last_timestamp,omitempty"`
	TotalEvents         int               `json:"total_events"`
	OnEventsCount       int               `json:"on_events_count"`
	OffEventsCount      int               `json:"off_events_count"`
	TotalOperatingHours float64           `json:"total_operating_hours"`
	LastSessionHours    float64           `json:"last_session_hours"`
	ScanPlaneReady      bool              `json:"scan_plane_ready"`
	SafetyInterlocks    []string          `json:"safety_interlocks"`
	RecentRecords       []AutoTableRecord `json:"recent_records"`
}

var (
	autoTableSiteRegex = regexp.MustCompile(`(?i)^\s*SITE\s*:\s*(.+)`)
	autoTableLineRegex = regexp.MustCompile(`(?i)^\s*(\d{6})\s+([A-Za-z]{3}\s+[A-Za-z]{3}\s+\d+\s+\d{2}:\d{2}:\d{2}\s+\d{4})\s+STATUS\s*:\s*(ON|OFF)`)
)

// ParseAutoTableContent procesa el log de la mesa del paciente AutoTable.log.
func ParseAutoTableContent(content string) ([]AutoTableRecord, AutoTableSummary) {
	var records []AutoTableRecord
	summary := AutoTableSummary{
		CurrentStatus:    "UNKNOWN",
		SafetyInterlocks: []string{},
		RecentRecords:    []AutoTableRecord{},
	}

	if strings.TrimSpace(content) == "" {
		return records, summary
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	var prevTimestamp *time.Time
	var prevStatus string
	var totalOperatingSeconds float64
	var lastSessionSeconds float64

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if match := autoTableSiteRegex.FindStringSubmatch(line); len(match) > 1 {
			summary.SiteName = strings.TrimSpace(match[1])
			continue
		}

		if match := autoTableLineRegex.FindStringSubmatch(line); len(match) > 3 {
			dateCode := match[1]
			dateTimeStr := match[2]
			status := strings.ToUpper(match[3])

			parsedTime, _ := parseMRIDateTime(dateTimeStr)
			epoch := parsedTime.Unix()

			var durationStr string
			if prevTimestamp != nil && !parsedTime.IsZero() {
				diff := parsedTime.Sub(*prevTimestamp)
				if diff > 0 {
					hours := int(diff.Hours())
					mins := int(diff.Minutes()) % 60
					if hours > 24 {
						days := hours / 24
						durationStr = fmt.Sprintf("%dd %dh", days, hours%24)
					} else if hours > 0 {
						durationStr = fmt.Sprintf("%dh %dm", hours, mins)
					} else {
						durationStr = fmt.Sprintf("%dm", mins)
					}

					if prevStatus == "ON" {
						totalOperatingSeconds += diff.Seconds()
						lastSessionSeconds = diff.Seconds()
					}
				}
			}

			rec := AutoTableRecord{
				RawLine:          line,
				DateCode:         dateCode,
				DateTime:         dateTimeStr,
				Timestamp:        parsedTime,
				Epoch:            epoch,
				Status:           status,
				DurationPrevious: durationStr,
			}

			records = append(records, rec)
			tCopy := parsedTime
			prevTimestamp = &tCopy
			prevStatus = status

			summary.TotalEvents++
			if status == "ON" {
				summary.OnEventsCount++
			} else if status == "OFF" {
				summary.OffEventsCount++
			}
		}
	}

	if len(records) > 0 {
		last := records[len(records)-1]
		summary.CurrentStatus = last.Status
		summary.LastEventTime = last.DateTime
		if !last.Timestamp.IsZero() {
			tCopy := last.Timestamp
			summary.LastTimestamp = &tCopy
		}
		summary.ScanPlaneReady = last.Status == "ON"

		summary.TotalOperatingHours = math.Round((totalOperatingSeconds/3600.0)*10) / 10
		summary.LastSessionHours = math.Round((lastSessionSeconds/3600.0)*10) / 10

		recentCount := len(records)
		if recentCount > 50 {
			recentCount = 50
		}
		summary.RecentRecords = make([]AutoTableRecord, recentCount)
		for i := 0; i < recentCount; i++ {
			summary.RecentRecords[i] = records[len(records)-1-i]
		}
	}

	return records, summary
}


// ============================================================================
// 9. Hardware, Imán y Criogenia (HART_History.log & Configurelx2mx.log)
// ============================================================================

// MRIHardwareBoard representa una tarjeta electrónica o módulo FRU registrado por HART.
type MRIHardwareBoard struct {
	Name         string `json:"name"`
	Location     string `json:"location"`
	LastSeenDate string `json:"last_seen_date"`
	Subsystem    string `json:"subsystem"`
}

// MRIConfigAuditEntry representa la auditoría de un archivo de configuración HWO / .cfg.
type MRIConfigAuditEntry struct {
	HWOFile          string `json:"hwo_file"`
	SourceConfigFile string `json:"source_config_file"`
	SourceModTime    string `json:"source_mod_time"`
	Changed          bool   `json:"changed"`
	Status           string `json:"status"` // "MODIFIED" o "VERIFIED"
}

// MRIHardwareMagnetSummary consolida la información del imán, placa UTNS, gradientes, RF/SAR y auditoría MRconfig.cfg.
type MRIHardwareMagnetSummary struct {
	// Imán y Criogenia
	MagnetStrengthGauss int     `json:"magnet_strength_gauss"`
	MagnetStrengthTesla float64 `json:"magnet_strength_tesla"`
	LarmorFrequencyMHz  float64 `json:"larmor_frequency_mhz"`
	ResShimPowerSup     int     `json:"res_shim_power_sup"`
	CryoMode            string  `json:"cryo_mode"`
	GoverningBody       string  `json:"governing_body"`

	// Placa UTNS y hardware clave (HART)
	UTNSBoardDetected   bool   `json:"utns_board_detected"`
	UTNSBoardName       string `json:"utns_board_name"`
	UTNSBoardSlot       string `json:"utns_board_slot"`
	UTNSLastSeen        string `json:"utns_last_seen"`
	UTNSConfigOverride  string `json:"utns_config_override"`
	TotalBoardsDetected int    `json:"total_boards_detected"`

	// Gradientes
	GradientCoilType      int    `json:"gradient_coil_type"`
	GradientCoilLabel     string `json:"gradient_coil_label"`
	GradContIrmsAmps      int    `json:"grad_cont_irms_amps"`
	GradientSystemDelayUs int    `json:"gradient_system_delay_us"`
	MaxGradShim           int    `json:"max_grad_shim"`
	GradientUpdateTimeUs  int    `json:"gradient_update_time_us"`

	// RF & SAR Hardware Limits
	MaxB1Peak             float64 `json:"max_b1_peak"`
	RFDelayUs             int     `json:"rf_delay_us"`
	NumDRFs               int     `json:"num_drfs"`
	MaxRFOutputPowerBodyW int     `json:"max_rf_output_power_body_w"`
	MaxRFOutputPowerHeadW int     `json:"max_rf_output_power_head_w"`
	MaxRFEnergyBody       float64 `json:"max_rf_energy_body"`
	MaxRFEnergyHead       float64 `json:"max_rf_energy_head"`
	MaxRFDutyCycle        float64 `json:"max_rf_duty_cycle"`
	PMFullScaleSARBody    float64 `json:"pm_full_scale_sar_body"`
	PMFullScaleSARHead    float64 `json:"pm_full_scale_sar_head"`

	// dB/dt & Mesa / Isocentro
	DBdtNormalLimit       int `json:"dbdt_normal_limit"`
	DBdtFirstControlLimit int `json:"dbdt_first_control_limit"`
	DBdtHardwareLimit     int `json:"dbdt_hardware_limit"`
	IsoVectorZ            int `json:"iso_vector_z"`
	TableLimit            int `json:"table_limit"`

	// Motor de Reconstrucción (RTDaq / Medcam)
	ReconProcessors    int    `json:"recon_processors"`
	ReconMemory        string `json:"recon_memory"`
	ReconProcessorType string `json:"recon_processor_type"`

	// Auditoría de Configuración (/w/config/MRconfig.cfg)
	MRConfigPath         string                `json:"mr_config_path"`
	MRConfigLastModified string                `json:"mr_config_last_modified"`
	MRConfigModified     bool                  `json:"mr_config_modified"`
	ConfigAudits         []MRIConfigAuditEntry `json:"config_audits"`
	HardwareBoards       []MRIHardwareBoard    `json:"hardware_boards"`
}

var (
	reHARTMagnetStrength = regexp.MustCompile(`(?i)<Magnet\s+Strength\s*=\s*(\d+)`)
	reHARTUTNSOverride   = regexp.MustCompile(`(?i)<record\s+id="res_utns\d*"\s+override="([^"]*)"`)
	reHARTBoardRow       = regexp.MustCompile(`(\d{1,2}/\d{1,2}/20\d\d)\s+([A-Za-z0-9#\-\./ ]{3,32}?)\s{2,}([A-Za-z0-9#\-\./ _]{3,40}?)(?:\s{2,}|\n)`)
	reHARTTimeLike       = regexp.MustCompile(`^\d{1,2}\.\d{1,2}\.\d{1,2}`)

	reCfgKeyVal       = regexp.MustCompile(`^\s*([A-Za-z0-9_]+)\s*=\s*(.+?)\s*$`)
	reCfgFilesHWO     = regexp.MustCompile(`Files are\s+(\S+\.xml)([A-Z][a-z]{2}\s+[A-Z][a-z]{2}\s+\d+\s+\d{2}:\d{2}:\d{2}\s+\d{4})`)
	reCfgSourceFile   = regexp.MustCompile(`^\s*(/\S+\.(?:cfg|dat|cfg\.[A-Z]+))([A-Z][a-z]{2}\s+[A-Z][a-z]{2}\s+\d+\s+\d{2}:\d{2}:\d{2}\s+\d{4})`)
	reCfgFileModified = regexp.MustCompile(`^File modified\s+(/\S+)`)
)

func classifyHARTSubsystem(name, location string) string {
	combined := strings.ToUpper(name + " " + location)
	switch {
	case strings.Contains(combined, "UTNS") || strings.Contains(combined, "RRF") || strings.Contains(combined, "EXCITER") || strings.Contains(combined, "RF-") || strings.Contains(combined, "RCVR") || strings.Contains(combined, "NB RF"):
		return "RF / RRF Cabinet"
	case strings.Contains(combined, "GRADIENT"):
		return "Gradients"
	case strings.Contains(combined, "MCD") || strings.Contains(combined, "MULTICOIL") || strings.Contains(combined, "DCB") || strings.Contains(combined, "DRIVER MODULE"):
		return "Driver / Multicoil"
	case strings.Contains(combined, "PATIENT HANDLING") || strings.Contains(combined, "PHPS"):
		return "Patient Handling"
	case strings.Contains(combined, "MAGNET") || strings.Contains(combined, "SRI3"):
		return "Magnet Room"
	case strings.Contains(combined, "MGD"):
		return "MGD Control Rack"
	case strings.Contains(combined, "ASC CHASSIS"):
		return "ASC Chassis"
	default:
		return "Host / System"
	}
}

func sanitizeBinaryToASCII(raw string) string {
	var sb strings.Builder
	sb.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		b := raw[i]
		if (b >= 32 && b <= 126) || b == '\n' || b == '\t' {
			sb.WriteByte(b)
		} else {
			sb.WriteByte(' ')
		}
	}
	return sb.String()
}

// ParseMRIHardwareAndMagnet procesa HART_History.log y Configurelx2mx.log para extraer el estado del imán, UTNS, gradientes y auditoría de configuración.
func ParseMRIHardwareAndMagnet(hartContent string, configContent string) MRIHardwareMagnetSummary {
	summary := MRIHardwareMagnetSummary{
		CryoMode:       "Superconductor 1.5T (Helio Líquido)",
		MRConfigPath:   "/w/config/MRconfig.cfg",
		ConfigAudits:   []MRIConfigAuditEntry{},
		HardwareBoards: []MRIHardwareBoard{},
	}

	// 1. Parseo de HART_History.log
	if strings.TrimSpace(hartContent) != "" {
		cleanHart := sanitizeBinaryToASCII(hartContent)

		if m := reHARTMagnetStrength.FindStringSubmatch(cleanHart); len(m) > 1 {
			if g, err := strconv.Atoi(m[1]); err == nil && g > 0 {
				summary.MagnetStrengthGauss = g
			}
		}

		if m := reHARTUTNSOverride.FindStringSubmatch(cleanHart); len(m) > 1 {
			summary.UTNSConfigOverride = fmt.Sprintf("override=%s", m[1])
		}

		boardOrder := []string{}
		boardMap := map[string]MRIHardwareBoard{}
		for _, m := range reHARTBoardRow.FindAllStringSubmatch(cleanHart, -1) {
			dt := strings.TrimSpace(m[1])
			name := strings.TrimSpace(m[2])
			loc := strings.TrimSpace(m[3])

			if name == "" || loc == "" {
				continue
			}
			upperName := strings.ToUpper(name)
			upperLoc := strings.ToUpper(loc)
			if strings.HasPrefix(upperName, "NIL") || strings.HasPrefix(upperName, "COMMENTS") ||
				upperName == "EMPTY" || upperLoc == "NIL" || upperLoc == "M" ||
				strings.Contains(upperLoc, "DA 8DA") || reHARTTimeLike.MatchString(name) {
				continue
			}

			if _, exists := boardMap[name]; !exists {
				boardOrder = append(boardOrder, name)
			}
			boardMap[name] = MRIHardwareBoard{
				Name:         name,
				Location:     loc,
				LastSeenDate: dt,
				Subsystem:    classifyHARTSubsystem(name, loc),
			}

			if strings.Contains(upperName, "UTNS") {
				summary.UTNSBoardDetected = true
				summary.UTNSBoardName = name
				summary.UTNSBoardSlot = loc
				summary.UTNSLastSeen = dt
			}
		}

		for _, k := range boardOrder {
			summary.HardwareBoards = append(summary.HardwareBoards, boardMap[k])
		}
		summary.TotalBoardsDetected = len(summary.HardwareBoards)
	}

	// 2. Parseo de Configurelx2mx.log
	if strings.TrimSpace(configContent) != "" {
		scanner := bufio.NewScanner(strings.NewReader(configContent))
		var currentHWO string
		var pendingSource string
		var pendingModTime string
		auditIndex := map[string]int{}

		addOrUpdateAudit := func(hwo, src, modTime string, changed bool) {
			if hwo == "" || src == "" {
				return
			}
			key := hwo + "|" + src
			status := "VERIFIED"
			if changed {
				status = "MODIFIED"
			}
			if idx, ok := auditIndex[key]; ok {
				if changed {
					summary.ConfigAudits[idx].Changed = true
					summary.ConfigAudits[idx].Status = "MODIFIED"
				}
				if modTime != "" {
					summary.ConfigAudits[idx].SourceModTime = modTime
				}
				return
			}
			auditIndex[key] = len(summary.ConfigAudits)
			summary.ConfigAudits = append(summary.ConfigAudits, MRIConfigAuditEntry{
				HWOFile:          hwo,
				SourceConfigFile: src,
				SourceModTime:    modTime,
				Changed:          changed,
				Status:           status,
			})
		}

		for scanner.Scan() {
			line := scanner.Text()
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}

			if m := reCfgFilesHWO.FindStringSubmatch(line); len(m) > 1 {
				parts := strings.Split(m[1], "/")
				currentHWO = parts[len(parts)-1]
				pendingSource = ""
				pendingModTime = ""
				continue
			}

			if m := reCfgSourceFile.FindStringSubmatch(line); len(m) > 2 {
				pendingSource = strings.TrimSpace(m[1])
				pendingModTime = strings.TrimSpace(m[2])
				if pendingSource == "/w/config/MRconfig.cfg" {
					summary.MRConfigLastModified = pendingModTime
				}
				addOrUpdateAudit(currentHWO, pendingSource, pendingModTime, false)
				continue
			}

			if m := reCfgFileModified.FindStringSubmatch(trimmed); len(m) > 1 {
				modFile := strings.TrimSpace(m[1])
				if modFile == "/w/config/MRconfig.cfg" {
					summary.MRConfigModified = true
				}
				addOrUpdateAudit(currentHWO, modFile, pendingModTime, true)
				continue
			}

			if m := reCfgKeyVal.FindStringSubmatch(trimmed); len(m) > 2 {
				key := m[1]
				val := strings.TrimSpace(m[2])
				switch key {
				case "FieldStrength":
					if v, err := strconv.Atoi(val); err == nil && v > 0 {
						summary.MagnetStrengthGauss = v
					}
				case "ResShimPowerSup":
					if v, err := strconv.Atoi(val); err == nil {
						summary.ResShimPowerSup = v
					}
				case "GradientCoilType":
					if v, err := strconv.Atoi(val); err == nil {
						summary.GradientCoilType = v
					}
				case "GradContIrms":
					if v, err := strconv.Atoi(val); err == nil {
						summary.GradContIrmsAmps = v
					}
				case "GradientSystemDelayX":
					if v, err := strconv.Atoi(val); err == nil {
						summary.GradientSystemDelayUs = v
					}
				case "maxGradShim":
					if v, err := strconv.Atoi(val); err == nil {
						summary.MaxGradShim = v
					}
				case "actualGradientUpdateTime":
					if v, err := strconv.Atoi(val); err == nil {
						summary.GradientUpdateTimeUs = v
					}
				case "maxB1Peak":
					if v, err := strconv.ParseFloat(val, 64); err == nil {
						summary.MaxB1Peak = v
					}
				case "RFDelay":
					if v, err := strconv.Atoi(val); err == nil {
						summary.RFDelayUs = v
					}
				case "numDRFs":
					if v, err := strconv.Atoi(val); err == nil {
						summary.NumDRFs = v
					}
				case "maxHWRFOutputPowerB":
					if v, err := strconv.Atoi(val); err == nil {
						summary.MaxRFOutputPowerBodyW = v
					}
				case "maxHWRFOutputPowerH":
					if v, err := strconv.Atoi(val); err == nil {
						summary.MaxRFOutputPowerHeadW = v
					}
				case "maxHWRFEnergyB":
					if v, err := strconv.ParseFloat(val, 64); err == nil {
						summary.MaxRFEnergyBody = v
					}
				case "maxHWRFEnergyH":
					if v, err := strconv.ParseFloat(val, 64); err == nil {
						summary.MaxRFEnergyHead = v
					}
				case "maxHWRFDutyCycleB":
					if v, err := strconv.ParseFloat(val, 64); err == nil {
						summary.MaxRFDutyCycle = v
					}
				case "PM_FS_SAR_RF_B":
					if v, err := strconv.ParseFloat(val, 64); err == nil {
						summary.PMFullScaleSARBody = v
					}
				case "PM_FS_SAR_RF_H":
					if v, err := strconv.ParseFloat(val, 64); err == nil {
						summary.PMFullScaleSARHead = v
					}
				case "dbdtIECNormal":
					if v, err := strconv.Atoi(val); err == nil {
						summary.DBdtNormalLimit = v
					}
				case "dbdtIECFirstControl":
					if v, err := strconv.Atoi(val); err == nil {
						summary.DBdtFirstControlLimit = v
					}
				case "dbdtIECHardwareControl":
					if v, err := strconv.Atoi(val); err == nil {
						summary.DBdtHardwareLimit = v
					}
				case "isoVectorZ":
					if v, err := strconv.Atoi(val); err == nil {
						summary.IsoVectorZ = v
					}
				case "tableLimit":
					if v, err := strconv.Atoi(val); err == nil {
						summary.TableLimit = v
					}
				case "Number_Recon_Processors":
					if v, err := strconv.Atoi(val); err == nil {
						summary.ReconProcessors = v
					}
				case "Amount_of_Recon_Memory":
					summary.ReconMemory = val
				case "Processor_Type":
					summary.ReconProcessorType = val
				case "GoverningBody":
					summary.GoverningBody = strings.ToUpper(val)
				}
			}
		}
	}

	// Derivados físicos del imán
	if summary.MagnetStrengthGauss > 0 {
		summary.MagnetStrengthTesla = math.Round((float64(summary.MagnetStrengthGauss)/10000.0)*100) / 100
		summary.LarmorFrequencyMHz = math.Round((summary.MagnetStrengthTesla*42.5774785)*1000) / 1000
	}

	if summary.GradientCoilType > 0 {
		if summary.GradientCoilType == 2 {
			summary.GradientCoilLabel = "Type 2 (Whole-Body / EchoSpeed)"
		} else {
			summary.GradientCoilLabel = fmt.Sprintf("Type %d", summary.GradientCoilType)
		}
	}

	return summary
}
