package parser

import (
	"bufio"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// ============================================================================
// 10. MXTRACEFILE.LOG & MULTI-LOG PRESCAN (SmartPrescan Gains & Max B1 Factors)
// ============================================================================

// MRIMxTraceB1Factor representa un factor Max B1 transmitido reportado por TA App en MxTraceFile.log.
type MRIMxTraceB1Factor struct {
	Timestamp       string  `json:"timestamp"`
	RootNode        string  `json:"root_node"`
	MaxB1MicroTesla float64 `json:"max_b1_ut"`
	SourceFile      string  `json:"source_file"`
}

// MRIMxTracePrescanRecord representa un registro de calibración SmartPrescan extraído de MxTraceFile.log.
type MRIMxTracePrescanRecord struct {
	Timestamp            string    `json:"timestamp"`
	Mode                 string    `json:"mode"` // "UPDATE_DETAILS"
	RFCoil               string    `json:"rf_coil,omitempty"`
	ScanPlane            string    `json:"scan_plane,omitempty"`
	Channels             int       `json:"channels,omitempty"`
	GradientCoilType     int       `json:"gradient_coil_type,omitempty"`
	CenterFrequencyHz    int64     `json:"center_frequency_hz"`
	CenterFrequencyMHz   float64   `json:"center_frequency_mhz"`
	CalculatedTesla      float64   `json:"calculated_tesla"`
	TransmitGainDB       int       `json:"transmit_gain_db"`
	AnalogReceiveGainDB  int       `json:"analog_receive_gain_db"`
	DigitalReceiveGainDB int       `json:"digital_receive_gain_db"`
	XShim                int       `json:"x_shim"`
	YShim                int       `json:"y_shim"`
	ZShim                int       `json:"z_shim"`
	SaveCF               bool      `json:"save_cf"`
	SaveTG               bool      `json:"save_tg"`
	SaveAutoShim         bool      `json:"save_auto_shim"`
	SaveRN               bool      `json:"save_rn"`
	ReceiverNoiseValues  []float64 `json:"receiver_noise_values,omitempty"`
	SourceFile           string    `json:"source_file"`
}

// MRIMxTraceSummary consolida los factores B1 transmitidos, bobina Rx y ganancias analógicas/digitales de MxTraceFile.log.
type MRIMxTraceSummary struct {
	LastMaxB1MicroTesla   float64                   `json:"last_max_b1_ut"`
	B1Factors             []MRIMxTraceB1Factor      `json:"b1_factors"`
	LastValidPrescan      *MRIMxTracePrescanRecord  `json:"last_valid_prescan,omitempty"`
	LastRFCoil            string                    `json:"last_rf_coil"`
	LastScanPlane         string                    `json:"last_scan_plane"`
	LastChannels          int                       `json:"last_channels"`
	LastGradientCoilType  int                       `json:"last_gradient_coil_type"`
	LastReceiverNoise     []float64                 `json:"last_receiver_noise"`
	PrescanHistory        []MRIMxTracePrescanRecord `json:"prescan_history"`
	TotalSmartPrescanRuns int                       `json:"total_smart_prescan_runs"`
	HWSGainEventsCount    int                       `json:"hws_gain_events_count"`
	SourceFiles           []string                  `json:"source_files"`
}

var (
	mxB1Regex = regexp.MustCompile(`Produce Max B1 from TA App:\s*(\S+)\s*:\s*([0-9]+(?:\.[0-9]+)?)`)

	mxRxPlaneRegex = regexp.MustCompile(`scanPlane\s*=\s*(\S+)`)
	mxRxCoilRegex  = regexp.MustCompile(`rfCoil\s*=\s*(\S+)`)
	mxRxGradRegex  = regexp.MustCompile(`gradientCoilType\s*=\s*(\d+)`)
	mxRxChanRegex  = regexp.MustCompile(`numberOfChannels\s*=\s*(\d+)`)

	mxUpdatePrescanRegex = regexp.MustCompile(
		`CF\s*=\s*(-?\d+)\s+TG\s*=\s*(-?\d+)\s+xShim\s*=\s*(-?\d+)\s+yShim\s*=\s*(-?\d+)\s+zShim\s*=\s*(-?\d+)\s+ARG\s*=\s*(-?\d+)\s+DRG\s*=\s*(-?\d+)`,
	)
)

// ParseMxTraceContent extrae factores B1 transmitidos (TA App), ganancias analógicas/digitales (ARG/DRG),
// frecuencia central, shims y metadatos SmartPrescan desde un archivo MxTraceFile.log*.
func ParseMxTraceContent(content string, sourceFile string) MRIMxTraceSummary {
	summary := MRIMxTraceSummary{
		B1Factors:         []MRIMxTraceB1Factor{},
		LastReceiverNoise: []float64{},
		PrescanHistory:    []MRIMxTracePrescanRecord{},
		SourceFiles:       []string{},
	}
	if strings.TrimSpace(content) == "" {
		return summary
	}
	if sourceFile != "" {
		summary.SourceFiles = append(summary.SourceFiles, sourceFile)
	}

	var (
		currentCoil      string
		currentPlane     string
		currentChannels  int
		currentGradType  int
		currentNoiseVals []float64
	)

	scanner := bufio.NewScanner(strings.NewReader(content))
	// MxTraceFile.log puede tener líneas extensas con dumps XML o vectores de canales
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		ts := ""
		body := line
		if idx := strings.Index(line, "::::"); idx >= 0 {
			ts = strings.TrimSpace(line[:idx])
			body = strings.TrimSpace(line[idx+4:])
		}

		// 1. Factor Max B1 transmitido desde TA App
		if strings.Contains(body, "Produce Max B1 from TA App:") {
			if m := mxB1Regex.FindStringSubmatch(body); len(m) >= 3 {
				if val, err := strconv.ParseFloat(m[2], 64); err == nil {
					rounded := math.Round(val*1000) / 1000
					factor := MRIMxTraceB1Factor{
						Timestamp:       ts,
						RootNode:        m[1],
						MaxB1MicroTesla: rounded,
						SourceFile:      sourceFile,
					}
					summary.B1Factors = append(summary.B1Factors, factor)
					summary.LastMaxB1MicroTesla = rounded
				}
			}
			continue
		}

		// 2. SmartPrescan Rx Info (Bobina, Plano, Canales, Tipo de Gradientes)
		if strings.Contains(body, "SmartPrescan :: Rx Info:") {
			summary.TotalSmartPrescanRuns++
			if m := mxRxCoilRegex.FindStringSubmatch(body); len(m) >= 2 {
				currentCoil = m[1]
				summary.LastRFCoil = currentCoil
			}
			if m := mxRxPlaneRegex.FindStringSubmatch(body); len(m) >= 2 {
				currentPlane = m[1]
				summary.LastScanPlane = currentPlane
			}
			if m := mxRxChanRegex.FindStringSubmatch(body); len(m) >= 2 {
				if ch, err := strconv.Atoi(m[1]); err == nil {
					currentChannels = ch
					summary.LastChannels = ch
				}
			}
			if m := mxRxGradRegex.FindStringSubmatch(body); len(m) >= 2 {
				if gt, err := strconv.Atoi(m[1]); err == nil {
					currentGradType = gt
					summary.LastGradientCoilType = gt
				}
			}
			continue
		}

		// 3. Vector de ruido de recepción (SmartPrescan :: RN = 1.0;0.0;...)
		if strings.Contains(body, "SmartPrescan :: RN =") {
			parts := strings.SplitN(body, "RN =", 2)
			if len(parts) == 2 {
				rawVals := strings.Split(strings.TrimSpace(parts[1]), ";")
				parsedNoise := make([]float64, 0, len(rawVals))
				for _, rv := range rawVals {
					rv = strings.TrimSpace(rv)
					if rv == "" {
						continue
					}
					if fv, err := strconv.ParseFloat(rv, 64); err == nil {
						parsedNoise = append(parsedNoise, math.Round(fv*1000)/1000)
					}
				}
				if len(parsedNoise) > 0 {
					currentNoiseVals = parsedNoise
					summary.LastReceiverNoise = parsedNoise
				}
			}
			continue
		}

		// 4. Valores de Prescan completados (updateSmartPrescanDetails)
		if strings.Contains(body, "updateSmartPrescanDetails") && strings.Contains(body, "prescan Values:") {
			if m := mxUpdatePrescanRegex.FindStringSubmatch(body); len(m) >= 8 {
				cf, _ := strconv.ParseInt(m[1], 10, 64)
				tg, _ := strconv.Atoi(m[2])
				xs, _ := strconv.Atoi(m[3])
				ys, _ := strconv.Atoi(m[4])
				zs, _ := strconv.Atoi(m[5])
				arg, _ := strconv.Atoi(m[6])
				drg, _ := strconv.Atoi(m[7])

				cfMHz := math.Round((float64(cf)/1000000.0)*1000000) / 1000000
				tesla := math.Round((cfMHz/42.576)*100) / 100

				var noiseCopy []float64
				if len(currentNoiseVals) > 0 {
					noiseCopy = append([]float64(nil), currentNoiseVals...)
				}

				rec := MRIMxTracePrescanRecord{
					Timestamp:            ts,
					Mode:                 "UPDATE_DETAILS",
					RFCoil:               currentCoil,
					ScanPlane:            currentPlane,
					Channels:             currentChannels,
					GradientCoilType:     currentGradType,
					CenterFrequencyHz:    cf,
					CenterFrequencyMHz:   cfMHz,
					CalculatedTesla:      tesla,
					TransmitGainDB:       tg,
					AnalogReceiveGainDB:  arg,
					DigitalReceiveGainDB: drg,
					XShim:                xs,
					YShim:                ys,
					ZShim:                zs,
					SaveCF:               strings.Contains(body, "saveCenterFrequency true"),
					SaveTG:               strings.Contains(body, "saveTransmitGain true"),
					SaveAutoShim:         strings.Contains(body, "saveAutoShim true"),
					SaveRN:               strings.Contains(body, "saveReceiverNoise true"),
					ReceiverNoiseValues:  noiseCopy,
					SourceFile:           sourceFile,
				}
				summary.PrescanHistory = append(summary.PrescanHistory, rec)
				recCopy := rec
				summary.LastValidPrescan = &recCopy
			}
			continue
		}

		// 5. Eventos de servicios hardware de ganancia RF / Frecuencia central
		if strings.Contains(body, "AnalogReceiveGainHWS") ||
			strings.Contains(body, "DigitalReceiveGainHWS") ||
			strings.Contains(body, "CenterFrequencyHWS") {
			summary.HWSGainEventsCount++
		}
	}

	return summary
}

// MergeMxTraceSummaries combina múltiples resúmenes de MxTraceFile.log en orden cronológico (más antiguo -> más reciente)
// y devuelve listas ordenadas más-reciente-primero para consumo directo en la interfaz.
func MergeMxTraceSummaries(summaries ...MRIMxTraceSummary) MRIMxTraceSummary {
	merged := MRIMxTraceSummary{
		B1Factors:         []MRIMxTraceB1Factor{},
		LastReceiverNoise: []float64{},
		PrescanHistory:    []MRIMxTracePrescanRecord{},
		SourceFiles:       []string{},
	}

	seenSources := make(map[string]bool)
	var allB1 []MRIMxTraceB1Factor
	var allPrescans []MRIMxTracePrescanRecord

	for _, s := range summaries {
		for _, sf := range s.SourceFiles {
			if sf != "" && !seenSources[sf] {
				seenSources[sf] = true
				merged.SourceFiles = append(merged.SourceFiles, sf)
			}
		}

		allB1 = append(allB1, s.B1Factors...)
		allPrescans = append(allPrescans, s.PrescanHistory...)

		if s.LastMaxB1MicroTesla > 0 {
			merged.LastMaxB1MicroTesla = s.LastMaxB1MicroTesla
		}
		if s.LastValidPrescan != nil && s.LastValidPrescan.CenterFrequencyHz > 0 {
			cp := *s.LastValidPrescan
			merged.LastValidPrescan = &cp
		}
		if s.LastRFCoil != "" {
			merged.LastRFCoil = s.LastRFCoil
		}
		if s.LastScanPlane != "" {
			merged.LastScanPlane = s.LastScanPlane
		}
		if s.LastChannels > 0 {
			merged.LastChannels = s.LastChannels
		}
		if s.LastGradientCoilType > 0 {
			merged.LastGradientCoilType = s.LastGradientCoilType
		}
		if len(s.LastReceiverNoise) > 0 {
			merged.LastReceiverNoise = append([]float64(nil), s.LastReceiverNoise...)
		}

		merged.TotalSmartPrescanRuns += s.TotalSmartPrescanRuns
		merged.HWSGainEventsCount += s.HWSGainEventsCount
	}

	// Invertir a más reciente primero y limitar tamaño
	const maxItems = 60
	for i := len(allB1) - 1; i >= 0 && len(merged.B1Factors) < maxItems; i-- {
		merged.B1Factors = append(merged.B1Factors, allB1[i])
	}
	for i := len(allPrescans) - 1; i >= 0 && len(merged.PrescanHistory) < maxItems; i-- {
		merged.PrescanHistory = append(merged.PrescanHistory, allPrescans[i])
	}

	return merged
}

// ExtractTrailingScnOutPrescan recupera el último bloque corba_lxprescaninfo.* de un archivo scn.out*
// incluso si el archivo rotó antes de registrar Got scanStopped() o operator did [Scan].
func ExtractTrailingScnOutPrescan(content string) MRIPrescanValues {
	var best MRIPrescanValues
	var cur MRIPrescanValues
	var curNoise []float64

	flush := func() {
		if cur.CenterFrequencyHz > 0 {
			if len(curNoise) > 0 {
				cur.ReceiverNoiseStdDev = append([]float64(nil), curNoise...)
				var sum float64
				for _, v := range curNoise {
					sum += v
				}
				cur.AvgNoiseStdDev = math.Round((sum/float64(len(curNoise)))*1000) / 1000
			}
			best = cur
		}
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "corba_lxprescaninfo.centerFrequency =") {
			flush()
			cur = MRIPrescanValues{}
			curNoise = nil
			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				freq, _ := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
				cur.CenterFrequencyHz = freq
				cur.CenterFrequencyMHz = math.Round((float64(freq)/1000000.0)*1000000) / 1000000
				cur.CalculatedTesla = math.Round((cur.CenterFrequencyMHz/42.576)*100) / 100
			}
		} else if strings.Contains(line, "corba_lxprescaninfo.transmitGain =") {
			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				cur.TransmitGain, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		} else if strings.Contains(line, "corba_lxprescaninfo.analogReceiveGain =") {
			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				cur.AnalogReceiveGain, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		} else if strings.Contains(line, "corba_lxprescaninfo.digitalReceiveGain =") {
			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				cur.DigitalReceiveGain, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		} else if strings.Contains(line, "corba_lxprescaninfo.xShim =") {
			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				cur.XShim, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		} else if strings.Contains(line, "corba_lxprescaninfo.yShim =") {
			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				cur.YShim, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		} else if strings.Contains(line, "corba_lxprescaninfo.zShim =") {
			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				cur.ZShim, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		} else if strings.Contains(line, "corba_lxprescaninfo.receiverNoiseStdDev =") {
			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				if nv, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64); err == nil {
					curNoise = append(curNoise, math.Round(nv*1000)/1000)
				}
			}
		}
	}
	flush()
	return best
}
