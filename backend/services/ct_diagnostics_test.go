package services

import (
	"os"
	"strings"
	"testing"
)

const sampleUS04ToUS08Log = `
SR 101
1794000001	0	1	Thu Nov  5 09:56:29 2026	260134640	2
	tgp	tgp_subsys
scCradle.c		110

Thu Nov  5 09:56:29 2026
Host : Table Gantry Processor    Ermes # : 260134640
Exception Class : Secondary    Severity : Pri/Soft
Function : TABLE : Cradle Clutch
Scan Type : Helical Scan: 34800/1/1

Cradle clutch line forward 2 is disconnected.

EN 101

SR 102
1794000002	0	1	Thu Nov  5 09:56:30 2026	260134642	2
	tgp	tgp_subsys
scCradle.c		112

Thu Nov  5 09:56:30 2026
Host : Table Gantry Processor    Ermes # : 260134642
Exception Class : Secondary    Severity : Pri/Soft
Function : TABLE : Cradle Clutch
Scan Type : Helical Scan: 34800/1/1

Cradle clutch line reverse 2 is disconnected.

EN 102

SR 103
1794000003	0	1	Thu Nov  5 09:56:31 2026	260134640	2
	tgp	tgp_subsys
scCradle.c		110

Thu Nov  5 09:56:31 2026
Host : Table Gantry Processor    Ermes # : 260134640
Exception Class : Secondary    Severity : Pri/Soft
Function : TABLE : Cradle Clutch
Scan Type : Helical Scan: 34800/1/1

Cradle clutch line forward 2 is disconnected.

EN 103

SR 201
1794844450	0	1	Mon Nov 16 15:54:10 2026	260100090	2
	tgp	tgp_subsys
scIsrService.c		165

Mon Nov 16 15:54:10 2026
Host : Table Gantry Processor    Ermes # : 260100090
Exception Class : Abort    Severity : Primary
Function : SYSTEM MONITORING : HVDC Monitor
Scan Type : None/Unknown Scan: 0/0/0

PDU KSS Contactor Status.
The Kss Contactor Status Signal changed state unexpectedly.
Contactor Status: Open.

EN 201

SR 202
1794844451	1	1	Mon Nov 16 15:54:11 2026	260118236	2
	orp	orp_subsys
gen_exec.cxx		2699

Mon Nov 16 15:54:11 2026
Host : Jedi    Ermes # : 260118236
Exception Class : Abort    Severity : Primary
Function : No System Function Reported
Scan Type : None/Unknown Scan: 0/0/0

(70-0501)DC bus out of range.
Z6,Z7= 87h,1h

EN 202

SR 203
1794844452	2	1	Mon Nov 16 15:54:12 2026	260118238	2
	orp	orp_subsys
gen_exec.cxx		2699

Mon Nov 16 15:54:12 2026
Host : Jedi    Ermes # : 260118238
Exception Class : Abort    Severity : Secondary
Function : No System Function Reported
Scan Type : None/Unknown Scan: 0/0/0

(70-0503)Inverter Gate Power Supply error.
Z6,Z7= 99h,0h

EN 203

SR 204
1794844453	3	1	Mon Nov 16 15:54:13 2026	260118276	2
	orp	orp_subsys
gen_exec.cxx		2699

Mon Nov 16 15:54:13 2026
Host : Jedi    Ermes # : 260118276
Exception Class : Abort    Severity : Primary
Function : No System Function Reported
Scan Type : None/Unknown Scan: 0/0/0

(110-0904)HEMIT error detected by rotor board.
Z6,Z7= 0h,0h

EN 204

SR 205
1794844454	4	1	Mon Nov 16 15:54:14 2026	260100192	2
	tgp	tgp_subsys
scSgbTubeMgr.c		1006

Mon Nov 16 15:54:14 2026
Host : Table Gantry Processor    Ermes # : 260100192
Exception Class : Secondary    Severity : Pri/Soft
Function : No System Function Reported
Scan Type : None/Unknown Scan: 0/0/0

Liquid Bearing tube rotor is decelerating to stop unexpectedly.
Stopped gantry rotation to prevent the tube from fatal damage.

EN 205

SR 301
1795791176	0	1	Fri Nov 27 14:52:56 2026	260133189	2
	tgp	tgp_subsys
collimator.c		410

Fri Nov 27 14:52:56 2026
Host : Table Gantry Processor    Ermes # : 260133189
Exception Class : Abort    Severity : Primary
Function : COLLIMATOR : Filter B
Scan Type : Helical Scan: 34865/1/1

Filter B positioning error: motor position: 7741 encoder position: 7727 target position: 7742.

EN 301

SR 302
1795791176	1	1	Fri Nov 27 14:52:56 2026	260101023	2
	tgp	tgp_subsys
ccb_notify.c		215

Fri Nov 27 14:52:56 2026
Host : Table Gantry Processor    Ermes # : 260101023
Exception Class : Abort    Severity : Secondary
Function : COLLIMATOR : CCB
Scan Type : Helical Scan: 34865/1/1

CCB notification received for collimator Filter B fault.

EN 302

SR 303
1795791176	2	1	Fri Nov 27 14:52:56 2026	245043	4
	ct99	scanRx
scan_abort.c		98

Scan Type : Helical Scan: 34865/1/1
Scan aborted due to collimator subsystem fault.

EN 303

SR 304
1795791176	3	1	Fri Nov 27 14:52:56 2026	245213	4
	ct99	scanRx
scan_abort.c		112

Scan Type : Helical Scan: 34865/1/1
Scan cancelled by system error during Helical acquisition.

EN 304

SR 401
1796296755	0	1	Thu Dec  3 11:19:15 2026	210000441	4
	ct99	dms
CallbackHandlers.cxx		247

Image space allocation failed. size 344960000 Error code: -1

EN 401

SR 402
1796296755	1	1	Thu Dec  3 11:19:15 2026	200502003	4
	ct99	scanRx
srx_sma_manage_image_space.c		1015

Function: No system function reported
Cannot allocate image space for 625 images, allocated 0 images.

EN 402

SR 403
1796296755	2	1	Thu Dec  3 11:19:15 2026	200109012	4
	ct99	scanRx
UIRxToScanner.cxx		1623

Function: Data Acquisition : OC Processing
Image Allocation Failed.  Cannot build scan request.

EN 403
`

func TestUS04_US05_US06_US07_US08_GoldenReferenceScenarios(t *testing.T) {
	thresholds := DefaultCTDiagnosticThresholds()
	thresholds.ClutchRecurrenceMinCount = 2

	report, err := AnalyzeCT99Diagnostics(sampleUS04ToUS08Log, "gesys_ct99.log", thresholds)
	if err != nil {
		t.Fatalf("AnalyzeCT99Diagnostics retornó error: %v", err)
	}

	// ---- US-04: Conteo bruto exacto vs códigos distintos sin deduplicar ----
	if report.RawCountsSummary.TotalRawRecords != 15 {
		t.Fatalf("US-04 TotalRawRecords esperado=15, obtenido=%d", report.RawCountsSummary.TotalRawRecords)
	}
	if report.RawCountsSummary.DistinctCodes != 14 {
		t.Fatalf("US-04 DistinctCodes esperado=14, obtenido=%d", report.RawCountsSummary.DistinctCodes)
	}
	if report.RawCountsSummary.Deduplicated {
		t.Errorf("US-04 Deduplicated debe ser false")
	}
	if report.RawCountsSummary.GroupedIncidentsCount != 4 {
		t.Errorf("US-04 GroupedIncidentsCount esperado=4, obtenido=%d", report.RawCountsSummary.GroupedIncidentsCount)
	}
	if len(report.RawCountsSummary.CodeCounts) != 14 {
		t.Errorf("US-04 CodeCounts esperado=14 entradas, obtenido=%d", len(report.RawCountsSummary.CodeCounts))
	}
	if report.RawCountsSummary.CodeCounts[0].ErmesCode != "260134640" || report.RawCountsSummary.CodeCounts[0].Count != 2 {
		t.Errorf("US-04 Top código esperado=260134640 (2x), obtenido=%s (%dx)",
			report.RawCountsSummary.CodeCounts[0].ErmesCode, report.RawCountsSummary.CodeCounts[0].Count)
	}

	// ---- US-05: Mesa / Embrague ----
	clutch := report.Cases.MesaEmbrague
	if !clutch.Detected || !clutch.Recurrent {
		t.Fatalf("US-05 esperaba Detected=true y Recurrent=true, obtenido=%+v", clutch)
	}
	if clutch.Code260134640Count != 2 || clutch.Code260134642Count != 1 || clutch.TotalClutchWarnings != 3 {
		t.Errorf("US-05 conteos inesperados: 640=%d 642=%d total=%d",
			clutch.Code260134640Count, clutch.Code260134642Count, clutch.TotalClutchWarnings)
	}
	if len(clutch.ChannelsDetected) != 1 || clutch.ChannelsDetected[0] != "2" {
		t.Errorf("US-05 canal esperado=[2], obtenido=%v", clutch.ChannelsDetected)
	}
	if clutch.PercentageOfTotal != 20.0 {
		t.Errorf("US-05 porcentaje esperado=20.0, obtenido=%.2f", clutch.PercentageOfTotal)
	}
	if clutch.ConfirmationStatus != "pending_field_measurement" {
		t.Errorf("US-05 ConfirmationStatus inesperado: %q", clutch.ConfirmationStatus)
	}

	// ---- US-06: Filtro B / Aborto de escaneo ----
	fb := report.Cases.FiltroBAborto
	if !fb.Detected || fb.TotalEpisodes != 1 || fb.TotalLinkedEvents != 4 {
		t.Fatalf("US-06 esperaba 1 episodio con 4 eventos, obtenido=%+v", fb)
	}
	epFB := fb.Episodes[0]
	if epFB.ExamSeriesScan != "34865/1/1" {
		t.Errorf("US-06 ExamSeriesScan esperado=34865/1/1, obtenido=%q", epFB.ExamSeriesScan)
	}
	if !epFB.SameSecondTie || !strings.Contains(strings.ToLower(epFB.OrderingWarning), "orden físico") {
		t.Errorf("US-06 debía marcar empate en mismo segundo y advertencia de orden físico: tie=%v warn=%q",
			epFB.SameSecondTie, epFB.OrderingWarning)
	}
	if epFB.MotorPosition == nil || *epFB.MotorPosition != 7741 ||
		epFB.EncoderPosition == nil || *epFB.EncoderPosition != 7727 ||
		epFB.TargetPosition == nil || *epFB.TargetPosition != 7742 {
		t.Errorf("US-06 posiciones incorrectas: motor=%v encoder=%v target=%v",
			epFB.MotorPosition, epFB.EncoderPosition, epFB.TargetPosition)
	}
	if epFB.EncoderTargetDelta == nil || *epFB.EncoderTargetDelta != -15 {
		t.Errorf("US-06 delta encoder-target esperado=-15, obtenido=%v", epFB.EncoderTargetDelta)
	}
	if !epFB.HasFilterBFault || !epFB.HasCCBNotification || !epFB.HasScanAbort {
		t.Errorf("US-06 flags de cadena incompletos: %+v", epFB)
	}

	// ---- US-07: Reserva de Imágenes ----
	img := report.Cases.ReservaImagenes
	if !img.Detected || img.TotalEpisodes != 1 || img.TotalFailedEvents != 3 {
		t.Fatalf("US-07 esperaba 1 episodio con 3 eventos, obtenido=%+v", img)
	}
	epImg := img.Episodes[0]
	if !epImg.SequenceComplete || len(epImg.CodesPresent) != 3 {
		t.Errorf("US-07 esperaba secuencia completa 3/3, obtenido=%v", epImg.CodesPresent)
	}
	if epImg.RequestedBytes == nil || *epImg.RequestedBytes != 344960000 {
		t.Errorf("US-07 RequestedBytes esperado=344960000, obtenido=%v", epImg.RequestedBytes)
	}
	if epImg.RequestedImages == nil || *epImg.RequestedImages != 625 ||
		epImg.AllocatedImages == nil || *epImg.AllocatedImages != 0 {
		t.Errorf("US-07 imágenes esperadas=625/0, obtenido=%v/%v", epImg.RequestedImages, epImg.AllocatedImages)
	}
	if epImg.ConfirmationStatus != "pending_capacity_or_dms_check" {
		t.Errorf("US-07 ConfirmationStatus inesperado: %q", epImg.ConfirmationStatus)
	}

	// ---- US-08: Cascada PDU / JEDI ----
	pdu := report.Cases.PDUJedi
	if !pdu.Detected || pdu.TotalEpisodes != 1 || pdu.TotalCascadeEvents != 5 {
		t.Fatalf("US-08 esperaba 1 episodio con 5 eventos, obtenido=%+v", pdu)
	}
	epPDU := pdu.Episodes[0]
	if !epPDU.CompleteCascade || len(epPDU.CodesPresent) != 5 || len(epPDU.MissingCodes) != 0 {
		t.Errorf("US-08 esperaba cascada completa 5/5, present=%v missing=%v", epPDU.CodesPresent, epPDU.MissingCodes)
	}
	if epPDU.DurationSeconds != 4 {
		t.Errorf("US-08 duración esperada=4s (15:54:10..14), obtenido=%ds", epPDU.DurationSeconds)
	}
	if !epPDU.HasKSSOpen || !epPDU.HasDCBusError || !epPDU.HasGateSupplyError || !epPDU.HasHEMITError || !epPDU.HasRotorStop {
		t.Errorf("US-08 faltan banderas de cascada: %+v", epPDU)
	}
	if epPDU.ConfirmationStatus != "pending_kss_origin_check" {
		t.Errorf("US-08 ConfirmationStatus inesperado: %q", epPDU.ConfirmationStatus)
	}
}

func TestUS04_US08_RealLocalCT99Log(t *testing.T) {
	const localLogPath = "/home/alvaro/Downloads/logsnuevo/log/gesys_ct99.log"
	rawBytes, err := os.ReadFile(localLogPath)
	if err != nil {
		t.Skipf("Archivo local %s no presente en este entorno: %v", localLogPath, err)
	}

	report, err := AnalyzeCT99Diagnostics(string(rawBytes), "gesys_ct99.log", DefaultCTDiagnosticThresholds())
	if err != nil {
		t.Fatalf("Error analizando log real: %v", err)
	}

	// US-04: conteo bruto exacto sin pérdida
	if report.RawCountsSummary.TotalRawRecords != 11102 || report.RawCountsSummary.DistinctCodes != 138 {
		t.Fatalf("US-04 log real esperado=11102/138, obtenido=%d/%d",
			report.RawCountsSummary.TotalRawRecords, report.RawCountsSummary.DistinctCodes)
	}
	// US-05: Mesa/Embrague detectado en canal 2
	if !report.Cases.MesaEmbrague.Detected || !report.Cases.MesaEmbrague.Recurrent {
		t.Errorf("US-05 esperaba recurrencia de embrague en log real")
	}
	if len(report.Cases.MesaEmbrague.ChannelsDetected) == 0 || report.Cases.MesaEmbrague.ChannelsDetected[0] != "2" {
		t.Errorf("US-05 esperaba canal 2 en log real, obtenido=%v", report.Cases.MesaEmbrague.ChannelsDetected)
	}
	// US-07: Reserva de imágenes detectada
	if !report.Cases.ReservaImagenes.Detected || report.Cases.ReservaImagenes.TotalEpisodes == 0 {
		t.Errorf("US-07 esperaba episodios de reserva de imágenes en log real")
	}
	// US-08: Cascada PDU/JEDI agrupada en episodio completo (5/5 códigos)
	if !report.Cases.PDUJedi.Detected || report.Cases.PDUJedi.TotalEpisodes != 1 {
		t.Errorf("US-08 esperaba 1 episodio PDU/JEDI agrupado en log real, obtenido=%d", report.Cases.PDUJedi.TotalEpisodes)
	}
	if !report.Cases.PDUJedi.Episodes[0].CompleteCascade {
		t.Errorf("US-08 esperaba cascada completa 5/5 en log real, present=%v missing=%v",
			report.Cases.PDUJedi.Episodes[0].CodesPresent, report.Cases.PDUJedi.Episodes[0].MissingCodes)
	}

	t.Logf("Log real US-04..US-08 validado | Raw=%d (%d códigos) | Embrague: 260134640=%d + 260134642=%d = %d (%.2f%%) ch=%v | ReservaImg: %d episodios (%d eventos) | PDU/JEDI: %d episodio (%d eventos, 5/5=%v)",
		report.RawCountsSummary.TotalRawRecords,
		report.RawCountsSummary.DistinctCodes,
		report.Cases.MesaEmbrague.Code260134640Count,
		report.Cases.MesaEmbrague.Code260134642Count,
		report.Cases.MesaEmbrague.TotalClutchWarnings,
		report.Cases.MesaEmbrague.PercentageOfTotal,
		report.Cases.MesaEmbrague.ChannelsDetected,
		report.Cases.ReservaImagenes.TotalEpisodes,
		report.Cases.ReservaImagenes.TotalFailedEvents,
		report.Cases.PDUJedi.TotalEpisodes,
		report.Cases.PDUJedi.TotalCascadeEvents,
		report.Cases.PDUJedi.Episodes[0].CompleteCascade,
	)
}
