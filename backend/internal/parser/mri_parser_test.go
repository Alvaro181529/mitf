package parser

import (
	"testing"
)

func TestParsePCFTContent(t *testing.T) {
	sample := `
   date/time                 temp  fan  shutdown enabled
   WED AUG 05 12:29:42 2026   29    1           1
   WED AUG 05 13:29:42 2026   30    1           1
   WED AUG 05 09:48:26 2026   27    0           1
   WED AUG 05 14:00:00 2026   33    1           1
`
	records, summary := ParsePCFTContent(sample)
	if len(records) != 4 {
		t.Fatalf("Esperaba 4 registros, obtuve %d", len(records))
	}

	if summary.MinTemp != 27 || summary.MaxTemp != 33 {
		t.Errorf("Temperaturas min/max incorrectas: %d / %d", summary.MinTemp, summary.MaxTemp)
	}

	if summary.FanFaultsCount != 1 {
		t.Errorf("Esperaba 1 fallo de ventilador, obtuve %d", summary.FanFaultsCount)
	}

	if summary.OverallThermalStatus != "CRITICAL" {
		t.Errorf("Esperaba estado CRITICAL por temp=33, obtuve %s", summary.OverallThermalStatus)
	}
}

func TestParseScnOutContent(t *testing.T) {
	sample := `
Thu Aug 06 2026
08:17:12.550	Initialize MsaPrintFile
12:05:22.556	...operator did [New Patient]
12:12:51.975	...operator did [Load Protocol]
12:12:51.975	   Protocol Selected is site/abdomen/L-SPINE RDC-25 BUENO/
12:13:04.187	MsaScanMgr::newCurrent: psd name = 'FGRE'
12:13:06.077	...operator did [Scan]
12:13:19.123	  corba_lxprescaninfo.centerFrequency = 63887363
12:13:19.123	  corba_lxprescaninfo.transmitGain = 153
12:13:19.123	  corba_lxprescaninfo.analogReceiveGain = 13
12:13:19.123	  corba_lxprescaninfo.digitalReceiveGain = 15
12:13:19.123	  corba_lxprescaninfo.xShim = 2
12:13:19.123	  corba_lxprescaninfo.yShim = -9
12:13:19.123	  corba_lxprescaninfo.zShim = -2
12:13:19.123	  corba_lxprescaninfo.receiverNoiseStdDev = 1.238904
12:13:42.347	Got scanStopped(0) stat=0, responding
12:13:42.347	LxMx: seqList is not empty. (scaned:1, reconed:0)
08:39:55.541	No of Successful Scan = 5 , No of Failed Scan = 0
`
	events, summary := ParseScnOutContent(sample)
	if len(events) == 0 {
		t.Fatalf("No se parsearon eventos de scn.out")
	}

	if summary.TotalPatientsExamined != 1 {
		t.Errorf("Esperaba 1 paciente, obtuve %d", summary.TotalPatientsExamined)
	}

	if summary.LastPrescan.CenterFrequencyHz != 63887363 {
		t.Errorf("Frecuencia Larmor incorrecta: %d", summary.LastPrescan.CenterFrequencyHz)
	}

	// 63.887 / 42.576 ~ 1.50 Tesla
	if summary.LastPrescan.CalculatedTesla != 1.50 {
		t.Errorf("Cálculo de campo Tesla incorrecto: %.2f (esperaba 1.50T)", summary.LastPrescan.CalculatedTesla)
	}

	if summary.SuccessfulScans != 5 {
		t.Errorf("Scans exitosos esperados 5, obtuve %d", summary.SuccessfulScans)
	}
}

func TestParsePSDSyserrContent(t *testing.T) {
	sample := `
EPIC ERROR LOG
Previous messages are stored in /usr/g/service/log/psd_syserr.log.bak

Wed Aug  5 12:29:42 2026
FSE: 12M5 Release, Compiler v3.2a
file ../epic_get.c line 747
ERROR 2217472: pigeosrot: CV not found

Wed Aug  5 12:29:42 2026
FSE: 12M5 Release, Compiler v3.2a
file ../epic_get.c line 747
ERROR 2217472: IRinCFH: CV not found
`
	records, summary := ParsePSDSyserrContent(sample)
	if len(records) != 2 {
		t.Fatalf("Esperaba 2 errores EPIC, obtuve %d", len(records))
	}

	if records[0].VariableName != "pigeosrot" {
		t.Errorf("Variable esperada 'pigeosrot', obtuve '%s'", records[0].VariableName)
	}

	if summary.TopFailingCVs["pigeosrot"] != 1 || summary.TopFailingCVs["IRinCFH"] != 1 {
		t.Errorf("Conteo de CVs incorrecto: %+v", summary.TopFailingCVs)
	}
}

func TestParseCoilIDContent(t *testing.T) {
	sample := `
 Date/Time                 Connector Status  BTE SerialId         CoilId
 TUE APR 28 18:46:24 2026  TOP       OUT
 TUE APR 28 18:46:24 2026  BOTTOM    OUT
 TUE APR 28 18:57:23 2026  BOTTOM    IN
 TUE APR 28 18:57:24 2026  BOTTOM    ID      NA  2700000013069b0f sgoghekdcn4imqo9qthpjpkk9t0skpng
 TUE APR 28 18:57:24 2026  BOTTOM    VALID
`
	events, summary := ParseCoilIDContent(sample)
	if len(events) != 5 {
		t.Fatalf("Esperaba 5 eventos, obtuve %d", len(events))
	}

	if summary.ValidationsCount != 1 {
		t.Errorf("Esperaba 1 validación, obtuve %d", summary.ValidationsCount)
	}

	if _, ok := summary.ActiveCoilsByPort["BOTTOM"]; !ok {
		t.Errorf("Se esperaba bobina activa en puerto BOTTOM")
	}
}

func TestParseTNSContent(t *testing.T) {
	sample := `
THU AUG 06 08:36:45 2026: Scan Start:
  Thresholds:   0x77   0x77   0x77   0x77   0x77   0x77   0x77   0x77
  Counters:   0xcc55 0xccb0 0xcc9d 0xcc23 0xce2c 0xce6c 0xce08 0xcd4b
  Difference: 0x0000 0x0000 0x0000 0x0000 0x0000 0x0000 0x0000 0x0000
`
	records, summary := ParseTNSContent(sample)
	if len(records) != 1 {
		t.Fatalf("Esperaba 1 barrido TNS, obtuve %d", len(records))
	}

	if summary.FaradayCageShielding != "INTEGRITY_VERIFIED" {
		t.Errorf("Blindaje esperado 'INTEGRITY_VERIFIED', obtuve '%s'", summary.FaradayCageShielding)
	}
}


func TestParseAutoTableContent(t *testing.T) {
	sample := `
SITE : Bluefield Regional Medical Ctr (GEHC)

051014 Fri Oct 14 08:58:57 2005                 STATUS : ON
060131 Tue Jan 31 10:38:40 2006                 STATUS : OFF
060228 Tue Feb 28 12:22:53 2006                 STATUS : ON
120402 Mon Apr 02 20:55:38 2012                 STATUS : OFF
191213 Fri Dec 13 08:31:35 2019                 STATUS : ON
`
	records, summary := ParseAutoTableContent(sample)
	if len(records) != 5 {
		t.Fatalf("Esperaba 5 registros, obtuve %d", len(records))
	}

	if summary.SiteName != "Bluefield Regional Medical Ctr (GEHC)" {
		t.Errorf("SiteName incorrecto: %s", summary.SiteName)
	}

	if summary.CurrentStatus != "ON" {
		t.Errorf("CurrentStatus esperado ON, obtuve %s", summary.CurrentStatus)
	}

	if !summary.ScanPlaneReady {
		t.Errorf("ScanPlaneReady debió ser true")
	}

	if summary.OnEventsCount != 3 {
		t.Errorf("OnEventsCount esperado 3, obtuve %d", summary.OnEventsCount)
	}

	if summary.OffEventsCount != 2 {
		t.Errorf("OffEventsCount esperado 2, obtuve %d", summary.OffEventsCount)
	}

	if len(summary.RecentRecords) != 5 {
		t.Errorf("RecentRecords esperado 5, obtuve %d", len(summary.RecentRecords))
	}
	if summary.RecentRecords[0].Status != "ON" || summary.RecentRecords[0].DateCode != "191213" {
		t.Errorf("El registro más reciente debe ser 191213 ON, obtuve %v", summary.RecentRecords[0])
	}
}


func TestParseMRIHardwareAndMagnet(t *testing.T) {
	hartSample := `
	<Magnet Strength = 15000 >
	<record id="res_utns3" override="1">
	    <name>UTNS 3</name>
	</record>
	18/5/2012    UTNS 3 Board                     RRF Slot 12 Rear
	30/4/2026    Gradient Processor               Gradient Cabinet
	4/8/2026     CAN Core Board                   Patient Handling Power Supply
`
	cfgSample := `
Files are /export/home/mx/host/config/current/MGSubsystemHWO.xmlWed Aug  5 17:03:18 2026
	/w/config/MRconfig.cfgThu Aug  6 08:15:10 2026
File modified /w/config/MRconfig.cfg
FieldStrength = 15000
ResShimPowerSup = 0
GradientCoilType = 2
GradContIrms = 185
GradientSystemDelayX = 152
maxGradShim = 280
actualGradientUpdateTime = 4
maxB1Peak = 25.0
RFDelay = 56
numDRFs = 8
maxHWRFOutputPowerB = 16000
maxHWRFOutputPowerH = 2000
Number_Recon_Processors = 4
Amount_of_Recon_Memory = 801 Mbytes
Processor_Type = PPC
GoverningBody = fda2
`
	sum := ParseMRIHardwareAndMagnet(hartSample, cfgSample)
	if sum.MagnetStrengthGauss != 15000 || sum.MagnetStrengthTesla != 1.50 {
		t.Errorf("Campo magnético incorrecto: %d G / %.2f T", sum.MagnetStrengthGauss, sum.MagnetStrengthTesla)
	}
	if !sum.UTNSBoardDetected || sum.UTNSBoardSlot != "RRF Slot 12 Rear" {
		t.Errorf("UTNS no detectado correctamente: %+v", sum)
	}
	if sum.GradientCoilType != 2 || sum.GradContIrmsAmps != 185 {
		t.Errorf("Gradientes incorrectos: type=%d irms=%d", sum.GradientCoilType, sum.GradContIrmsAmps)
	}
	if sum.ReconProcessors != 4 || sum.ReconProcessorType != "PPC" || sum.GoverningBody != "FDA2" {
		t.Errorf("Recon/GoverningBody incorrectos: %+v", sum)
	}
	if !sum.MRConfigModified || sum.MRConfigLastModified != "Thu Aug  6 08:15:10 2026" {
		t.Errorf("Auditoría MRconfig incorrecta: mod=%v time=%q", sum.MRConfigModified, sum.MRConfigLastModified)
	}
	if sum.TotalBoardsDetected != 3 {
		t.Errorf("Esperaba 3 placas HART, obtuve %d", sum.TotalBoardsDetected)
	}
}
