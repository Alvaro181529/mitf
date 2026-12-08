package parser

// Constantes versionadas del catálogo técnico GE Revolution EVO (US-10).
const (
	RulesetVersion     = "2.2.0"
	PrimaryGEManualDoc = "GE 5866660-8EN, Rev. 30"
	EquipmentReference = "GE Revolution EVO (gesys_ct99.log)"
	TimezonePolicyNote = "Horario del equipo — zona horaria sin confirmar (no se aplica conversión automática de huso horario)"
)

// GEManualReference vincula un caso/patrón técnico con su referencia oficial del manual de servicio GE (US-10).
type GEManualReference struct {
	ID                   string   `json:"id"`
	CaseCode             string   `json:"case_code"`
	USRef                string   `json:"us_ref"`
	Title                string   `json:"title"`
	ManualDocument       string   `json:"manual_document"`
	Section              string   `json:"section"`
	Subsystem            string   `json:"subsystem"`
	ErmesCodes           []string `json:"ermes_codes"`
	DefaultAlarmCategory string   `json:"default_alarm_category"`
	ImpactSummary        string   `json:"impact_summary"`
	VerificationGuidance string   `json:"verification_guidance"`
	ConfirmationRequired bool     `json:"confirmation_required"`
}

// ThresholdDescriptor documenta de forma auditable cada parámetro/ventana temporal utilizada en el análisis (US-10).
type ThresholdDescriptor struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Value   int    `json:"value"`
	Unit    string `json:"unit"`
	Purpose string `json:"purpose"`
}

// CTKnowledgeBaseMeta consolida la versión del motor, reglas metodológicas, umbrales y referencias GE (US-10).
type CTKnowledgeBaseMeta struct {
	MITFVersion          string                `json:"mitf_version"`
	RulesetVersion       string                `json:"ruleset_version"`
	PrimaryManual        string                `json:"primary_manual"`
	EquipmentReference   string                `json:"equipment_reference"`
	TimezonePolicy       string                `json:"timezone_policy"`
	MethodologyRules     []string              `json:"methodology_rules"`
	ThresholdDescriptors []ThresholdDescriptor `json:"threshold_descriptors"`
	ManualReferences     []GEManualReference   `json:"manual_references"`
}

// GetGEManualReferences devuelve el catálogo oficial de referencias técnicas GE Revolution EVO (US-10).
func GetGEManualReferences() []GEManualReference {
	return []GEManualReference{
		{
			ID:                   "REF-GE-CLUTCH",
			CaseCode:             "MESA_EMBRAGUE",
			USRef:                "US-05",
			Title:                "Mesa / Embrague de Camilla (Cradle Clutch Forward/Reverse)",
			ManualDocument:       PrimaryGEManualDoc,
			Section:              "Global Table Theory / GT1700V Theory & Clutch",
			Subsystem:            "Mesa del Paciente / GTCB",
			ErmesCodes:           []string{"260134640", "260134642"},
			DefaultAlarmCategory: AlarmCategoryWarning,
			ImpactSummary:        "Avisos recurrentes en línea de embrague (canal 2); no implica detención clínica por sí sola si los estudios completan.",
			VerificationGuidance: "Medir continuidad/resistencia en arnés de camilla, conectores del embrague electromagnético y entradas en tarjeta GTCB antes de reemplazar componentes.",
			ConfirmationRequired: true,
		},
		{
			ID:                   "REF-GE-FILTER-B",
			CaseCode:             "FILTRO_B_ABORTO",
			USRef:                "US-06",
			Title:                "Colimador Filtro B / Notificación CCB y Aborto de Escaneo",
			ManualDocument:       PrimaryGEManualDoc,
			Section:              "Collimator Functional Diagnostic Tests (Filter B / Home Signal)",
			Subsystem:            "Colimador / Tarjeta CCB / scanRx",
			ErmesCodes:           []string{"260133189", "260101023", "245043", "245213"},
			DefaultAlarmCategory: AlarmCategoryMajor,
			ImpactSummary:        "Aborto de escaneo helicoidal/axial por desfase entre posición de motor/encoder y objetivo del Filtro B.",
			VerificationGuidance: "Ejecutar pruebas funcionales de colimador, verificar señal de origen (home/origin sensor), estado mecánico del Filtro B y bus de tarjeta CCB.",
			ConfirmationRequired: true,
		},
		{
			ID:                   "REF-GE-IMAGE-ALLOC",
			CaseCode:             "RESERVA_IMAGENES",
			USRef:                "US-07",
			Title:                "Fallo de Reserva y Asignación de Espacio de Imágenes",
			ManualDocument:       PrimaryGEManualDoc,
			Section:              "Image Management / DMS Storage & Scan Request Allocation",
			Subsystem:            "Consola OC / DMS / Base de Datos de Imágenes",
			ErmesCodes:           []string{"210000441", "200502003", "200109012"},
			DefaultAlarmCategory: AlarmCategoryMajor,
			ImpactSummary:        "Fallo confirmado de reserva de espacio; impide construir la solicitud de escaneo (0 imágenes asignadas).",
			VerificationGuidance: "Verificar espacio libre en disco/almacenamiento de imágenes, integridad de la base DMS y depuración de estudios pendientes en consola.",
			ConfirmationRequired: true,
		},
		{
			ID:                   "REF-GE-PDU-JEDI",
			CaseCode:             "PDU_JEDI",
			USRef:                "US-08",
			Title:                "Cascada Eléctrica PDU KSS / Generador JEDI HVDC / Rotor",
			ManualDocument:       PrimaryGEManualDoc,
			Section:              "PDU KSS Contactor, JEDI HVDC Bus (70-0501 / 70-0503) & Rotor HEMIT (110-0904)",
			Subsystem:            "PDU / Generador JEDI / Tarjeta de Rotor",
			ErmesCodes:           []string{"260100090", "260118236", "260118238", "260118276", "260100192"},
			DefaultAlarmCategory: AlarmCategoryCritical,
			ImpactSummary:        "Apertura inesperada del contactor KSS seguida de pérdida de bus DC, gate supply, error HEMIT y parada protectora del rotor.",
			VerificationGuidance: "Inspeccionar cadena de interlocks de seguridad, contactor KSS en PDU, alimentación trifásica de acometida y diagnósticos JEDI/rotor; origen de apertura KSS pendiente de confirmación.",
			ConfirmationRequired: true,
		},
		{
			ID:                   "REF-GE-FALSE-POS",
			CaseCode:             "CONTROL_FALSOS_POSITIVOS",
			USRef:                "US-09",
			Title:                "Control de Falsos Positivos — STOP Operador y Continuidad Clínica",
			ManualDocument:       PrimaryGEManualDoc,
			Section:              "Console Push Button (GSCB) Operations & Prospective Exam Completion (UIRx)",
			Subsystem:            "Consola GSCB / scanmgr / scanRx",
			ErmesCodes:           []string{"260114056", "245279", "200109110"},
			DefaultAlarmCategory: AlarmCategoryWarning,
			ImpactSummary:        "Separa detenciones manuales por operador (no fallo de hardware) y documenta estudios finalizados exitosamente pese a avisos previos de embrague.",
			VerificationGuidance: "Confirmar con el tecnólogo los paros manuales [STOP SCAN] y preservar simultáneamente los avisos de embrague y los estudios completados para evitar sobre-escalamiento.",
			ConfirmationRequired: false,
		},
	}
}

// GetManualReferenceByCase busca una referencia del catálogo GE por CaseCode.
func GetManualReferenceByCase(caseCode string) (GEManualReference, bool) {
	for _, ref := range GetGEManualReferences() {
		if ref.CaseCode == caseCode {
			return ref, true
		}
	}
	return GEManualReference{}, false
}

// FormatManualReference retorna la cadena legible "Manual — Sección".
func FormatManualReference(ref GEManualReference) string {
	if ref.Section == "" {
		return ref.ManualDocument
	}
	return ref.ManualDocument + " — " + ref.Section
}
