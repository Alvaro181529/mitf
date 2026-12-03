package parser

import "testing"

func TestParseMxTraceContentAndMerge(t *testing.T) {
	prevLog := `
Wed 08/05/2026 07:45:12.100 PM EDT::::SmartPrescan :: Rx Info: LandmarkUID = 123 scanPlane = AXIAL shimCenterRAS: R = 0.0 , A = 0.0 , S = 0.0 scanCenterRAS: R = 0.0 , A = 0.0 , S = 0.0  rfCoil = NVHEAD  rfCoilType = 3 gradientMode = NONE gradientCoilType = 2 numberOfChannels = 8 autoShimSelection = 0 series number = 2
Wed 08/05/2026 07:47:30.203 PM EDT::::SmartPrescan :: SmartPrescanDecisionManager :::: Inside updateSmartPrescanDetails::::::::::  prescan Values: CF = 63887525 TG = 118 xShim = -1 yShim = -8 zShim = -9 ARG = 13 DRG = 14 saveCenterFrequency true saveTransmitGain true saveAutoShim true saveReceiverNoise true
`
	currLog := `
Thu 08/06/2026 08:17:25.456 AM EDT::::*** Produce Max B1 from TA App: .root:4 : 14.63199281321642
Thu 08/06/2026 08:17:26.165 AM EDT::::*** Produce Max B1 from TA App: .root:8 : 14.63199281321642
Thu 08/06/2026 08:39:23.037 AM EDT::::SmartPrescan :: Rx Info: LandmarkUID = 456 scanPlane = 3-PLANE shimCenterRAS: R = 0.0 , A = 0.0 , S = 0.0 scanCenterRAS: R = 0.0 , A = 0.0 , S = 0.0  rfCoil = 5NVPA  rfCoilType = 3 gradientMode = NONE gradientCoilType = 2 numberOfChannels = 5 autoShimSelection = 0 series number = 1
Thu 08/06/2026 08:39:23.037 AM EDT::::SmartPrescan :: RN = 1.0;0.0;0.0;0.0;0.0;
Thu 08/06/2026 08:39:24.100 AM EDT::::AnalogReceiveGainHWS :: propertyChange
`

	s1 := ParseMxTraceContent(prevLog, "MxTraceFile.log.1")
	s2 := ParseMxTraceContent(currLog, "MxTraceFile.log")
	merged := MergeMxTraceSummaries(s1, s2)

	if merged.LastMaxB1MicroTesla != 14.632 {
		t.Errorf("Max B1 esperado 14.632 uT, obtuve %.3f", merged.LastMaxB1MicroTesla)
	}
	if len(merged.B1Factors) != 2 {
		t.Fatalf("Esperaba 2 factores B1, obtuve %d", len(merged.B1Factors))
	}
	if merged.B1Factors[0].RootNode != ".root:8" {
		t.Errorf("Esperaba el más reciente .root:8 primero, obtuve %s", merged.B1Factors[0].RootNode)
	}
	if merged.LastRFCoil != "5NVPA" || merged.LastScanPlane != "3-PLANE" || merged.LastChannels != 5 {
		t.Errorf("Metadatos Rx Info incorrectos: coil=%s plane=%s ch=%d", merged.LastRFCoil, merged.LastScanPlane, merged.LastChannels)
	}
	if merged.LastValidPrescan == nil {
		t.Fatalf("Se esperaba LastValidPrescan no nulo desde MxTraceFile.log.1")
	}
	if merged.LastValidPrescan.CenterFrequencyHz != 63887525 ||
		merged.LastValidPrescan.TransmitGainDB != 118 ||
		merged.LastValidPrescan.AnalogReceiveGainDB != 13 ||
		merged.LastValidPrescan.DigitalReceiveGainDB != 14 ||
		merged.LastValidPrescan.XShim != -1 ||
		merged.LastValidPrescan.YShim != -8 ||
		merged.LastValidPrescan.ZShim != -9 {
		t.Errorf("Valores de prescan incorrectos: %+v", merged.LastValidPrescan)
	}
	if !merged.LastValidPrescan.SaveCF || !merged.LastValidPrescan.SaveTG || !merged.LastValidPrescan.SaveAutoShim || !merged.LastValidPrescan.SaveRN {
		t.Errorf("Flags save* incorrectos: %+v", merged.LastValidPrescan)
	}
	if len(merged.LastReceiverNoise) != 5 || merged.LastReceiverNoise[0] != 1.0 {
		t.Errorf("Vector RN incorrecto: %+v", merged.LastReceiverNoise)
	}
	if merged.HWSGainEventsCount != 1 {
		t.Errorf("HWSGainEventsCount esperado 1, obtuve %d", merged.HWSGainEventsCount)
	}
}

func TestExtractTrailingScnOutPrescan(t *testing.T) {
	sample := `
14:01:40.255	  corba_lxprescaninfo.centerFrequency = 63887408
14:01:40.255	  corba_lxprescaninfo.transmitGain = 111
14:01:40.255	  corba_lxprescaninfo.analogReceiveGain = 13
14:01:40.255	  corba_lxprescaninfo.digitalReceiveGain = 15
14:01:40.255	  corba_lxprescaninfo.xShim = 2
14:01:40.255	  corba_lxprescaninfo.yShim = -9
14:01:40.255	  corba_lxprescaninfo.zShim = -2
14:01:40.255	  corba_lxprescaninfo.receiverNoiseStdDev = 1.275700
`
	p := ExtractTrailingScnOutPrescan(sample)
	if p.CenterFrequencyHz != 63887408 || p.TransmitGain != 111 || p.AnalogReceiveGain != 13 || p.DigitalReceiveGain != 15 {
		t.Errorf("Trailing prescan incorrecto: %+v", p)
	}
	if p.AvgNoiseStdDev != 1.276 {
		t.Errorf("AvgNoiseStdDev esperado 1.276, obtuve %.3f", p.AvgNoiseStdDev)
	}
}
