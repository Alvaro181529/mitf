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
)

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

// GetCabinetThermalTelemetry obtiene la telemetría de pcft.log.
func (s *MRIService) GetCabinetThermalTelemetry(client *sshclient.SSHClient, lines int) ([]parser.PCFTRecord, parser.PCFTSummary, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogPCFT, lines)
	if err != nil {
		return nil, parser.PCFTSummary{OverallThermalStatus: "UNKNOWN"}, err
	}
	records, summary := parser.ParsePCFTContent(content)
	return records, summary, nil
}

// GetScnOutTelemetry obtiene las sesiones, protocolos y prescans de scn.out.
func (s *MRIService) GetScnOutTelemetry(client *sshclient.SSHClient, lines int) ([]parser.MRIScanEvent, parser.MRISessionSummary, error) {
	content, err := s.readRemoteOrLocalFile(client, MRILogScnOut, lines)
	if err != nil {
		return nil, parser.MRISessionSummary{}, err
	}
	events, summary := parser.ParseScnOutContent(content)
	return events, summary, nil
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

	// 2. Sesiones scn.out
	_, sessionSummary, _ := s.GetScnOutTelemetry(client, 2000)

	// 3. Bobinas coilid.log
	_, coilsSummary, _ := s.GetCoilsTelemetry(client, 500)

	// 4. Ruido RF tns.log
	_, noiseSummary, _ := s.GetRFNoiseTelemetry(client, 200)

	// 5. Errores de Secuencia EPIC psd_syserr.log
	_, epicSummary, _ := s.GetEPICSequenceErrors(client, 1000)

	// 6. Accesos remotos
	remoteAccess, _ := s.GetRemoteAccessTelemetry(client, 50)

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
		Timestamp:               time.Now().Format("2006-01-02 15:04:05"),
		ServerInfo:              sInfo,
	}

	return resp, nil
}
