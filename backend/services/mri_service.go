package services

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mitfv2/internal/parser"
	"mitfv2/internal/sshclient"
)

// Constantes con los nombres de archivos estándar del resonador GE LX/Mx
const (
	MRILogPCFT         = "pcft.log"
	MRILogScnOut       = "scn.out"
	MRILogPSDSyserr    = "psd_syserr.log"
	MRILogCoilID       = "coilid.log"
	MRILogTNS          = "tns.log"
	MRILogRemoteAccess = "remote_access.log"
	MRILogIMSState     = "IMS.state.log"
	MRILogAutoTable    = "AutoTable.log"
	MRILogHARTHistory  = "HART_History.log"
	MRILogConfigure    = "Configurelx2mx.log"
	MRILogMxTrace      = "MxTraceFile.log"
	MRILogMxTracePrev  = "MxTraceFile.log.1"
)

// MRIPrescanTelemetryResponse agrupa la telemetría multi-log de Prescan (scn.out* + MxTraceFile.log*).
type MRIPrescanTelemetryResponse struct {
	LastPrescan    parser.MRIPrescanValues  `json:"last_prescan"`
	PrescanSource  string                   `json:"prescan_source"`
	ScnSourceFiles []string                 `json:"scn_source_files"`
	Events         []parser.MRIScanEvent    `json:"events"`
	MxTrace        parser.MRIMxTraceSummary `json:"mx_trace"`
}

// MRISummaryResponse representa el estado global consolidado del resonador GE 1.5T.
type MRISummaryResponse struct {
	Modality                string                  `json:"modality"` // "MRI"
	ScannerModel            string                  `json:"scanner_model"`
	SoftwareRelease         string                  `json:"software_release"`
	StaticFieldTesla        float64                 `json:"static_field_tesla"`
	LarmorFrequencyMHz      float64                 `json:"larmor_frequency_mhz"`
	OverallStatus           string                  `json:"overall_status"` // "OPTIMAL", "WARNING", "CRITICAL"
	ThermalCabinet          parser.PCFTSummary      `json:"thermal_cabinet"`
	ActiveCoils             map[string]string       `json:"active_coils"`
	FaradayShielding        string                  `json:"faraday_shielding"`
	RFInterferenceAlerts    int                     `json:"rf_interference_alerts"`
	TotalPatientsExamined   int                     `json:"total_patients_examined"`
	TotalScansExecuted      int                     `json:"total_scans_executed"`
	SuccessfulScans         int                     `json:"successful_scans"`
	LastPrescan             parser.MRIPrescanValues `json:"last_prescan"`
	EPICSequenceErrorsCount int                     `json:"epic_sequence_errors_count"`
	TopFailingCVs           map[string]int          `json:"top_failing_cvs"`
	RecentRemoteOperations  int                     `json:"recent_remote_operations"`
	AutoTableStatus         string                  `json:"auto_table_status"`
	AutoTableSite           string                  `json:"auto_table_site"`
	Timestamp               string                  `json:"timestamp"`
	ServerInfo              map[string]interface{}  `json:"server_info"`
}

// MRIService orquesta la recolección, parseo y agregación de telemetría del Resonador Magnético.
type MRIService struct{}

// NewMRIService crea una instancia del servicio de resonador.
func NewMRIService() *MRIService {
	return &MRIService{}
}

// readRemoteOrLocalFile lee un archivo desde el cliente SSH o recurre al directorio local de desarrollo si la ruta no existe.
func (s *MRIService) readRemoteOrLocalFile(client *sshclient.SSHClient, filename string, lines int) (string, error) {
	if client != nil {
		content, err := client.ReadLogFile(filename, lines)
		if err == nil && len(strings.TrimSpace(content)) > 0 {
			return content, nil
		}
	}

	// Fallback local para desarrollo o testing si no hay conexión directa
	localFallbacks := []string{
		filepath.Join("/home/alvaro/Downloads/LOGS/resonador/log", filename),
		filepath.Join("data/ftp_logs/resonador", filename),
		filepath.Join("../data/ftp_logs/resonador", filename),
	}

	for _, p := range localFallbacks {
		if bytes, err := os.ReadFile(p); err == nil {
			str := string(bytes)
			if lines > 0 {
				split := strings.Split(str, "\n")
				if len(split) > lines {
					return strings.Join(split[len(split)-lines:], "\n"), nil
				}
			}
			return str, nil
		}
	}

	return "", fmt.Errorf("no se pudo leer el archivo de log %s ni por SSH ni en rutas locales", filename)
}

// discoverScnOutFiles lista los archivos scn.out* ordenados por fecha de modificación más reciente.
func (s *MRIService) discoverScnOutFiles(client *sshclient.SSHClient) []string {
	var files []string
	seen := make(map[string]bool)

	addFile := func(name string) {
		base := filepath.Base(strings.TrimSpace(name))
		if base == "" || !strings.HasPrefix(base, "scn.out") || seen[base] {
			return
		}
		seen[base] = true
		files = append(files, base)
	}

	if client != nil {
		remoteDir := strings.TrimRight(client.GetTarget().RemoteLogPath, "/")
		cmd := "ls -1t scn.out* 2>/dev/null"
		if remoteDir != "" {
			cmd = fmt.Sprintf("ls -1t %s/scn.out* 2>/dev/null", remoteDir)
		}
		if out, err := client.ExecuteCommand(cmd); err == nil {
			for _, line := range strings.Split(out, "\n") {
				addFile(line)
			}
		}
	}

	// Fallback estándar si no se listaron archivos por SSH
	if len(files) == 0 {
		for _, candidate := range []string{"scn.out", "scn.out.0", "scn.out.2", "scn.out.1"} {
			addFile(candidate)
		}
	}

	// Limitar a los 5 más recientes
	if len(files) > 5 {
		files = files[:5]
	}
	return files
}

// GetCabinetThermalTelemetry obtiene la telemetría de pcft.log.
func (s *MRIService) GetCabinetThermalTelemetry(client *sshclient.SSHClient, lines int) ([]parser.PCFTRecord, parser.PCFTSummary, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogPCFT, lines)
	if err != nil {
		return nil, parser.PCFTSummary{OverallThermalStatus: "UNKNOWN"}, err
	}
	records, summary := parser.ParsePCFTContent(content)
	return records, summary, nil
}

// GetScnOutTelemetryMultiLog lee scn.out y, si la sesión activa no completó un prescan válido,
// inspecciona los archivos rotados más recientes (scn.out.0, scn.out.2, etc.) para recuperar
// la última calibración corba_lxprescaninfo y consolidar los eventos.
func (s *MRIService) GetScnOutTelemetryMultiLog(client *sshclient.SSHClient, lines int) ([]parser.MRIScanEvent, parser.MRISessionSummary, []string, string, error) {
	candidates := s.discoverScnOutFiles(client)
	var (
		parsedFiles   []string
		prescanSource string
		primaryEvents []parser.MRIScanEvent
		primarySum    parser.MRISessionSummary
		hasPrimary    bool
		lastErr       error
	)

	readLines := lines
	if readLines <= 0 {
		readLines = 3000
	}

	for _, fname := range candidates {
		// Para archivos rotados leemos un rango más amplio para asegurar capturar el bloque corba_lxprescaninfo
		targetLines := readLines
		if fname != MRILogScnOut && targetLines < 4000 {
			targetLines = 4000
		}

		content, err := s.readRemoteOrLocalFile(client, fname, targetLines)
		if err != nil {
			lastErr = err
			continue
		}

		ev, sum := parser.ParseScnOutContent(content)
		if sum.LastPrescan.CenterFrequencyHz == 0 {
			if trailing := parser.ExtractTrailingScnOutPrescan(content); trailing.CenterFrequencyHz > 0 {
				sum.LastPrescan = trailing
			}
		}

		parsedFiles = append(parsedFiles, fname)

		if !hasPrimary {
			primaryEvents = ev
			primarySum = sum
			hasPrimary = true
			if sum.LastPrescan.CenterFrequencyHz > 0 {
				prescanSource = fname
				break
			}
			continue
		}

		// Combinar métricas históricas si el archivo principal aún no tenía prescan válido
		if sum.LastPrescan.CenterFrequencyHz > 0 {
			primarySum.LastPrescan = sum.LastPrescan
			prescanSource = fname
		}
		if primarySum.ActivePSD == "" && sum.ActivePSD != "" {
			primarySum.ActivePSD = sum.ActivePSD
		}
		if primarySum.ActiveCoil == "" && sum.ActiveCoil != "" {
			primarySum.ActiveCoil = sum.ActiveCoil
		}
		primarySum.TotalPatientsExamined += sum.TotalPatientsExamined
		primarySum.TotalProtocolsLoaded += sum.TotalProtocolsLoaded
		primarySum.TotalScansExecuted += sum.TotalScansExecuted
		primarySum.SuccessfulScans += sum.SuccessfulScans
		primarySum.FailedScans += sum.FailedScans

		// Antepone eventos del log rotado más reciente para mantener continuidad cronológica
		if len(ev) > 0 {
			combined := make([]parser.MRIScanEvent, 0, len(ev)+len(primaryEvents))
			combined = append(combined, ev...)
			combined = append(combined, primaryEvents...)
			primaryEvents = combined
		}

		if primarySum.LastPrescan.CenterFrequencyHz > 0 {
			break
		}
	}

	if !hasPrimary {
		return nil, parser.MRISessionSummary{}, parsedFiles, "", fmt.Errorf("no se pudo leer ningún archivo scn.out*: %v", lastErr)
	}

	// Mantener límite razonable en RecentEvents
	const maxEvents = 150
	if len(primaryEvents) > maxEvents {
		primaryEvents = primaryEvents[len(primaryEvents)-maxEvents:]
	}
	primarySum.RecentEvents = primaryEvents

	return primaryEvents, primarySum, parsedFiles, prescanSource, nil
}

// GetScnOutTelemetry obtiene las sesiones, protocolos y prescans con soporte multi-log (scn.out*).
func (s *MRIService) GetScnOutTelemetry(client *sshclient.SSHClient, lines int) ([]parser.MRIScanEvent, parser.MRISessionSummary, error) {
	events, summary, _, _, err := s.GetScnOutTelemetryMultiLog(client, lines)
	return events, summary, err
}

// GetMxTracePrescanTelemetry lee MxTraceFile.log.1 y MxTraceFile.log para extraer ganancias ARG/DRG,
// factores Max B1 transmitidos desde TA App y metadatos de SmartPrescan.
func (s *MRIService) GetMxTracePrescanTelemetry(client *sshclient.SSHClient) (parser.MRIMxTraceSummary, error) {
	var summaries []parser.MRIMxTraceSummary

	// Leer primero el rotado (más antiguo) y luego el activo (más reciente)
	if prevContent, err := s.readRemoteOrLocalFile(client, MRILogMxTracePrev, 8000); err == nil {
		summaries = append(summaries, parser.ParseMxTraceContent(prevContent, MRILogMxTracePrev))
	}
	if currContent, err := s.readRemoteOrLocalFile(client, MRILogMxTrace, 8000); err == nil {
		summaries = append(summaries, parser.ParseMxTraceContent(currContent, MRILogMxTrace))
	}

	if len(summaries) == 0 {
		return parser.MRIMxTraceSummary{
			B1Factors:         []parser.MRIMxTraceB1Factor{},
			LastReceiverNoise: []float64{},
			PrescanHistory:    []parser.MRIMxTracePrescanRecord{},
			SourceFiles:       []string{},
		}, fmt.Errorf("no se pudo leer %s ni %s", MRILogMxTrace, MRILogMxTracePrev)
	}

	return parser.MergeMxTraceSummaries(summaries...), nil
}

// GetMultiLogPrescanTelemetry consolida los logs scn.out* y MxTraceFile.log* para la vista completa de Prescan.
func (s *MRIService) GetMultiLogPrescanTelemetry(client *sshclient.SSHClient) (*MRIPrescanTelemetryResponse, error) {
	events, sessionSum, scnFiles, prescanSrc, scnErr := s.GetScnOutTelemetryMultiLog(client, 3000)
	mxTrace, mxErr := s.GetMxTracePrescanTelemetry(client)

	if scnErr != nil && mxErr != nil {
		return nil, fmt.Errorf("error leyendo telemetría de prescan (scn.out* y MxTraceFile.log*): %v / %v", scnErr, mxErr)
	}

	lastPrescan := sessionSum.LastPrescan

	// Si scn.out* no contenía prescan completado, usar el último válido de MxTraceFile.log*
	if lastPrescan.CenterFrequencyHz == 0 && mxTrace.LastValidPrescan != nil && mxTrace.LastValidPrescan.CenterFrequencyHz > 0 {
		lp := mxTrace.LastValidPrescan
		lastPrescan = parser.MRIPrescanValues{
			CenterFrequencyHz:   lp.CenterFrequencyHz,
			CenterFrequencyMHz:  lp.CenterFrequencyMHz,
			CalculatedTesla:     lp.CalculatedTesla,
			TransmitGain:        lp.TransmitGainDB,
			AnalogReceiveGain:   lp.AnalogReceiveGainDB,
			DigitalReceiveGain:  lp.DigitalReceiveGainDB,
			XShim:               lp.XShim,
			YShim:               lp.YShim,
			ZShim:               lp.ZShim,
			ReceiverNoiseStdDev: lp.ReceiverNoiseValues,
		}
		prescanSrc = lp.SourceFile
	}

	if events == nil {
		events = []parser.MRIScanEvent{}
	}
	if scnFiles == nil {
		scnFiles = []string{}
	}

	return &MRIPrescanTelemetryResponse{
		LastPrescan:    lastPrescan,
		PrescanSource:  prescanSrc,
		ScnSourceFiles: scnFiles,
		Events:         events,
		MxTrace:        mxTrace,
	}, nil
}

// GetEPICSequenceErrors obtiene los errores de variables de control en secuencias de pulsos.
func (s *MRIService) GetEPICSequenceErrors(client *sshclient.SSHClient, lines int) ([]parser.PSDSyserrRecord, parser.PSDSyserrSummary, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogPSDSyserr, lines)
	if err != nil {
		return nil, parser.PSDSyserrSummary{}, err
	}
	records, summary := parser.ParsePSDSyserrContent(content)
	return records, summary, nil
}

// GetCoilsTelemetry obtiene las conexiones, identificaciones y validaciones de bobinas RF.
func (s *MRIService) GetCoilsTelemetry(client *sshclient.SSHClient, lines int) ([]parser.MRICoilEvent, parser.MRICoilsSummary, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogCoilID, lines)
	if err != nil {
		return nil, parser.MRICoilsSummary{}, err
	}
	events, summary := parser.ParseCoilIDContent(content)
	return events, summary, nil
}

// GetRFNoiseTelemetry obtiene las mediciones del monitor de ruido de RF y jaula de Faraday.
func (s *MRIService) GetRFNoiseTelemetry(client *sshclient.SSHClient, lines int) ([]parser.MRINoiseRecord, parser.MRINoiseSummary, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogTNS, lines)
	if err != nil {
		return nil, parser.MRINoiseSummary{}, err
	}
	records, summary := parser.ParseTNSContent(content)
	return records, summary, nil
}

// GetRemoteAccessTelemetry obtiene el historial de comandos de servicio técnico ejecutados en el resonador.
func (s *MRIService) GetRemoteAccessTelemetry(client *sshclient.SSHClient, lines int) ([]parser.MRIRemoteAccessRecord, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogRemoteAccess, lines)
	if err != nil {
		return nil, err
	}
	return parser.ParseRemoteAccessContent(content), nil
}

// GetStorageIMSTelemetry obtiene la utilización de series e imágenes en el pool de almacenamiento.
func (s *MRIService) GetStorageIMSTelemetry(client *sshclient.SSHClient, lines int) ([]parser.MRIImageSeriesRecord, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogIMSState, lines)
	if err != nil {
		return nil, err
	}
	return parser.ParseIMSStateContent(content), nil
}

// GetAutoTableTelemetry obtiene el historial de eventos y estado de la mesa del paciente.
func (s *MRIService) GetAutoTableTelemetry(client *sshclient.SSHClient, lines int) ([]parser.AutoTableRecord, parser.AutoTableSummary, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogAutoTable, lines)
	if err != nil {
		return nil, parser.AutoTableSummary{}, err
	}
	records, summary := parser.ParseAutoTableContent(content)
	return records, summary, nil
}

// GetHardwareMagnetTelemetry lee HART_History.log y Configurelx2mx.log para el módulo de Imán, UTNS, Gradientes y Auditoría.
func (s *MRIService) GetHardwareMagnetTelemetry(client *sshclient.SSHClient) (parser.MRIHardwareMagnetSummary, error) {
	hartContent, hartErr := s.readRemoteOrLocalFile(client, MRILogHARTHistory, 4000)
	cfgContent, cfgErr := s.readRemoteOrLocalFile(client, MRILogConfigure, 4000)
	if hartErr != nil && cfgErr != nil {
		return parser.MRIHardwareMagnetSummary{}, fmt.Errorf("no se pudieron leer HART_History.log ni Configurelx2mx.log: %v / %v", hartErr, cfgErr)
	}
	summary := parser.ParseMRIHardwareAndMagnet(hartContent, cfgContent)
	return summary, nil
}

// ListVxWorksExceptionDumps busca archivos de excepción del OS VxWorks (vxExLg-*).
func (s *MRIService) ListVxWorksExceptionDumps(client *sshclient.SSHClient) ([]string, error) {
	var files []string

	if client != nil {
		if out, err := client.ExecuteCommand("ls -1 vxExLg-* traceSCexception* 2>/dev/null"); err == nil {
			for _, line := range strings.Split(out, "\n") {
				trimmed := strings.TrimSpace(line)
				if trimmed != "" {
					files = append(files, trimmed)
				}
			}
			if len(files) > 0 {
				return files, nil
			}
		}
	}

	// Fallback local
	localDir := "/home/alvaro/Downloads/LOGS/resonador/log"
	if entries, err := os.ReadDir(localDir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "vxExLg-") || strings.HasPrefix(e.Name(), "traceSCexception") {
				files = append(files, e.Name())
			}
		}
	}

	return files, nil
}

// GetMRISummary calcula la vista consolidada 360° de la salud y telemetría del resonador.
func (s *MRIService) GetMRISummary(client *sshclient.SSHClient) (*MRISummaryResponse, error) {
	// 1. Térmica pcft.log
	_, thermalSummary, _ := s.GetCabinetThermalTelemetry(client, 1000)

	// 2. Sesiones scn.out* (multi-log fallback)
	_, sessionSummary, _ := s.GetScnOutTelemetry(client, 2000)

	// Fallback adicional desde MxTraceFile.log* si scn.out* no trajo prescan
	if sessionSummary.LastPrescan.CenterFrequencyHz == 0 {
		if mxTrace, err := s.GetMxTracePrescanTelemetry(client); err == nil && mxTrace.LastValidPrescan != nil {
			lp := mxTrace.LastValidPrescan
			sessionSummary.LastPrescan = parser.MRIPrescanValues{
				CenterFrequencyHz:   lp.CenterFrequencyHz,
				CenterFrequencyMHz:  lp.CenterFrequencyMHz,
				CalculatedTesla:     lp.CalculatedTesla,
				TransmitGain:        lp.TransmitGainDB,
				AnalogReceiveGain:   lp.AnalogReceiveGainDB,
				DigitalReceiveGain:  lp.DigitalReceiveGainDB,
				XShim:               lp.XShim,
				YShim:               lp.YShim,
				ZShim:               lp.ZShim,
				ReceiverNoiseStdDev: lp.ReceiverNoiseValues,
			}
		}
	}

	// 3. Bobinas coilid.log
	_, coilsSummary, _ := s.GetCoilsTelemetry(client, 500)

	// 4. Ruido RF tns.log
	_, noiseSummary, _ := s.GetRFNoiseTelemetry(client, 200)

	// 5. Errores de Secuencia EPIC psd_syserr.log
	_, epicSummary, _ := s.GetEPICSequenceErrors(client, 1000)

	// 6. Accesos remotos
	remoteAccess, _ := s.GetRemoteAccessTelemetry(client, 50)

	// 7. Mesa del Paciente AutoTable.log
	_, autoTableSummary, _ := s.GetAutoTableTelemetry(client, 100)

	// Determinar estado global
	overall := "OPTIMAL"
	if thermalSummary.OverallThermalStatus == "CRITICAL" || noiseSummary.RFInterferenceCount > 0 {
		overall = "CRITICAL"
	} else if thermalSummary.OverallThermalStatus == "WARNING" || len(coilsSummary.FaultsDetected) > 0 || epicSummary.TotalErrors > 50 {
		overall = "WARNING"
	}

	tesla := 1.50
	larmorMHz := 63.887
	if sessionSummary.LastPrescan.CenterFrequencyMHz > 0 {
		larmorMHz = sessionSummary.LastPrescan.CenterFrequencyMHz
		tesla = sessionSummary.LastPrescan.CalculatedTesla
	}

	var sInfo map[string]interface{}
	if client != nil {
		t := client.GetTarget()
		sInfo = map[string]interface{}{
			"host":        t.SSHHost,
			"port":        t.SSHPort,
			"user":        t.SSHUser,
			"remote_path": t.RemoteLogPath,
			"ssh_mode":    client.GetMode(),
		}
	}

	resp := &MRISummaryResponse{
		Modality:                "MRI",
		ScannerModel:            "GE MRI 1.5T Signa LX/Mx",
		SoftwareRelease:         "12M5 (LX26 Release)",
		StaticFieldTesla:        tesla,
		LarmorFrequencyMHz:      math.Round(larmorMHz*1000) / 1000,
		OverallStatus:           overall,
		ThermalCabinet:          thermalSummary,
		ActiveCoils:             coilsSummary.ActiveCoilsByPort,
		FaradayShielding:        noiseSummary.FaradayCageShielding,
		RFInterferenceAlerts:    noiseSummary.RFInterferenceCount,
		TotalPatientsExamined:   sessionSummary.TotalPatientsExamined,
		TotalScansExecuted:      sessionSummary.TotalScansExecuted,
		SuccessfulScans:         sessionSummary.SuccessfulScans,
		LastPrescan:             sessionSummary.LastPrescan,
		EPICSequenceErrorsCount: epicSummary.TotalErrors,
		TopFailingCVs:           epicSummary.TopFailingCVs,
		RecentRemoteOperations:  len(remoteAccess),
		AutoTableStatus:         autoTableSummary.CurrentStatus,
		AutoTableSite:           autoTableSummary.SiteName,
		Timestamp:               time.Now().Format("2006-01-02 15:04:05"),
		ServerInfo:              sInfo,
	}

	return resp, nil
}
