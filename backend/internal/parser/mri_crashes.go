package parser

import (
	"bufio"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ============================================================================
// 11. CRASHES & EXCEPTIONS INSPECTOR (traceSCexception*, vxExLg-*, core.*)
// ============================================================================

// MRICrashFileEntry representa un archivo de excepción, traza o core dump del resonador.
type MRICrashFileEntry struct {
	Filename    string `json:"filename"`
	Category    string `json:"category"` // "TRACE_SC_EXCEPTION", "VXWORKS_EXCEPTION", "CORE_DUMP"
	SizeBytes   int64  `json:"size_bytes"`
	SizeHuman   string `json:"size_human"`
	ModTime     string `json:"mod_time"`
	Epoch       int64  `json:"epoch,omitempty"`
	ProcessName string `json:"process_name,omitempty"`
	Signal      int    `json:"signal,omitempty"`
	SignalName  string `json:"signal_name,omitempty"`
	PID         int    `json:"pid,omitempty"`
	PairedFile  string `json:"paired_file,omitempty"`
}

// MRIStackFrame representa un marco individual en un Stack Trace de VxWorks/PowerPC.
type MRIStackFrame struct {
	Address    string `json:"address"`
	Symbol     string `json:"symbol"`
	Offset     string `json:"offset,omitempty"`
	CallTarget string `json:"call_target,omitempty"`
	RawLine    string `json:"raw_line"`
}

// MRIVxWorksExceptionDetail contiene la disección forense de un archivo vxExLg-*.
type MRIVxWorksExceptionDetail struct {
	GeneratedBy     string          `json:"generated_by"`
	FaultedTask     string          `json:"faulted_task"`
	ExceptionType   string          `json:"exception_type"`
	ExceptionVector string          `json:"exception_vector"`
	ProgramCounter  string          `json:"program_counter"`
	MachineStateReg string          `json:"machine_state_reg"`
	DataAccessReg   string          `json:"data_access_reg"`
	ConditionReg    string          `json:"condition_reg"`
	DSISR           string          `json:"dsisr"`
	NearestSymbol   string          `json:"nearest_symbol"`
	StackTrace      []MRIStackFrame `json:"stack_trace"`
	Disassembly     []string        `json:"disassembly"`
	SuspendedTasks  []string        `json:"suspended_tasks"`
}

// MRITraceSectionSummary resume una sección "* Trace: <Nombre>" dentro de traceSCexception*.txt.
type MRITraceSectionSummary struct {
	Name       string `json:"name"`
	LineCount  int    `json:"line_count"`
	ErrorCount int    `json:"error_count"`
}

// MRITraceMatchLine representa una línea encontrada durante búsqueda forense o resaltado de error.
type MRITraceMatchLine struct {
	LineNumber int    `json:"line_number"`
	Section    string `json:"section"`
	Content    string `json:"content"`
	IsError    bool   `json:"is_error"`
}

// MRICoreDumpDetail contiene metadatos forenses de un volcado ELF core.dbwserver.*.
type MRICoreDumpDetail struct {
	ProcessName      string   `json:"process_name"`
	Signal           int      `json:"signal"`
	SignalName       string   `json:"signal_name"`
	PID              int      `json:"pid"`
	CrashTime        string   `json:"crash_time"`
	Epoch            int64    `json:"epoch"`
	ELFInfo          string   `json:"elf_info"`
	ExtractedStrings []string `json:"extracted_strings"`
}

// MRICrashFileInspection es la respuesta detallada al inspeccionar un archivo de crash o excepción.
type MRICrashFileInspection struct {
	Filename        string                     `json:"filename"`
	Category        string                     `json:"category"`
	TraceStartedAt  string                     `json:"trace_started_at,omitempty"`
	BoardTime       string                     `json:"board_time,omitempty"`
	TotalLines      int                        `json:"total_lines"`
	ErrorHighlights []MRITraceMatchLine        `json:"error_highlights"`
	Sections        []MRITraceSectionSummary   `json:"sections,omitempty"`
	VxWorksDetail   *MRIVxWorksExceptionDetail `json:"vxworks_detail,omitempty"`
	CoreDumpInfo    *MRICoreDumpDetail         `json:"core_dump_info,omitempty"`
	SearchQuery     string                     `json:"search_query,omitempty"`
	SectionFilter   string                     `json:"section_filter,omitempty"`
	SearchMatches   []MRITraceMatchLine        `json:"search_matches"`
	RawExcerpt      string                     `json:"raw_excerpt"`
}

// MRICrashSummaryResponse consolida el inventario de excepciones y volcados del resonador.
type MRICrashSummaryResponse struct {
	TotalFiles             int                        `json:"total_files"`
	TraceSCExceptionsCount int                        `json:"trace_sc_exceptions_count"`
	VxWorksExceptionsCount int                        `json:"vxworks_exceptions_count"`
	CoreDumpsCount         int                        `json:"core_dumps_count"`
	LatestCrashTime        string                     `json:"latest_crash_time"`
	TopFaultedTask         string                     `json:"top_faulted_task,omitempty"`
	TopExceptionType       string                     `json:"top_exception_type,omitempty"`
	TopNearestSymbol       string                     `json:"top_nearest_symbol,omitempty"`
	Files                  []MRICrashFileEntry        `json:"files"`
	RecentVxWorksPreview   *MRIVxWorksExceptionDetail `json:"recent_vxworks_preview,omitempty"`
}

var (
	traceSCEpochRegex = regexp.MustCompile(`^traceSCexception(\d+)(?:\.\d+)?\.txt$`)
	coreDumpNameRegex = regexp.MustCompile(`^core\.([^.]+)\.(\d+)\.(\d+)\.(\d+)$`)
	traceSectionRegex = regexp.MustCompile(`^\*\s*Trace:\s*(.+)$`)
	traceStartRegex   = regexp.MustCompile(`Trace started at\s+([^,]+),\s*UTC time:\s*([0-9.]+),\s*Board time:\s*([0-9.]+)`)
	vxStackFrameRegex = regexp.MustCompile(`^([0-9a-fA-F]+)\s+([^\s+]+)\s*(\+[0-9a-fA-F]+)?\s*:\s*(.*)$`)
	vxSymbolRegex     = regexp.MustCompile(`^(0x[0-9a-fA-F]+)\s+(\S+)\s+text`)
)

// SignalNameFromCode traduce un número de señal POSIX estándar a su descripción técnica.
func SignalNameFromCode(sig int) string {
	switch sig {
	case 4:
		return "SIGILL (Illegal Instruction)"
	case 6:
		return "SIGABRT (Aborted)"
	case 7:
		return "SIGBUS (Bus Error)"
	case 8:
		return "SIGFPE (Floating Point Exception)"
	case 11:
		return "SIGSEGV (Segmentation Fault)"
	case 15:
		return "SIGTERM (Terminated)"
	default:
		if sig > 0 {
			return fmt.Sprintf("SIG%d", sig)
		}
		return "UNKNOWN"
	}
}

func formatBytesHuman(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	kb := float64(b) / 1024.0
	if kb < 1024 {
		return fmt.Sprintf("%.1f KB", kb)
	}
	mb := kb / 1024.0
	return fmt.Sprintf("%.2f MB", mb)
}

// ClassifyCrashFilename determina la categoría y extrae metadatos codificados en el nombre del archivo.
func ClassifyCrashFilename(filename string) MRICrashFileEntry {
	base := filepath.Base(strings.TrimSpace(filename))
	entry := MRICrashFileEntry{
		Filename: base,
		Category: "UNKNOWN",
	}

	if strings.HasPrefix(base, "traceSCexception") {
		entry.Category = "TRACE_SC_EXCEPTION"
		entry.ProcessName = "ScanController (SCP)"
		if m := traceSCEpochRegex.FindStringSubmatch(base); len(m) >= 2 {
			if ep, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				entry.Epoch = ep
				entry.ModTime = time.Unix(ep, 0).UTC().Format("2006-01-02 15:04:05 UTC")
			}
		}
		return entry
	}

	if strings.HasPrefix(base, "vxExLg-") {
		entry.Category = "VXWORKS_EXCEPTION"
		entry.ProcessName = "VxWorks SCP Kernel"
		return entry
	}

	if strings.HasPrefix(base, "core.") {
		entry.Category = "CORE_DUMP"
		entry.ProcessName = "dbwserver"
		if m := coreDumpNameRegex.FindStringSubmatch(base); len(m) >= 5 {
			entry.ProcessName = m[1]
			sig, _ := strconv.Atoi(m[2])
			ep, _ := strconv.ParseInt(m[3], 10, 64)
			pid, _ := strconv.Atoi(m[4])
			entry.Signal = sig
			entry.SignalName = SignalNameFromCode(sig)
			entry.Epoch = ep
			entry.PID = pid
			if ep > 0 {
				entry.ModTime = time.Unix(ep, 0).UTC().Format("2006-01-02 15:04:05 UTC")
			}
		}
		return entry
	}

	return entry
}

// ParseCrashStatListing parsea la salida de `stat -c '%Y|%s|%n'` (ordenado por epoch descendente)
// o de `ls -l` como respaldo, y empareja traceSCexception*.txt con su vxExLg-* correspondiente.
func ParseCrashStatListing(output string) []MRICrashFileEntry {
	var files []MRICrashFileEntry
	seen := make(map[string]bool)

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 3)
		if len(parts) == 3 {
			epoch, _ := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
			sizeBytes, _ := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
			rawPath := strings.TrimSpace(parts[2])
			base := filepath.Base(rawPath)
			if base == "" || seen[base] {
				continue
			}

			entry := ClassifyCrashFilename(base)
			if entry.Category == "UNKNOWN" {
				continue
			}
			seen[base] = true
			entry.SizeBytes = sizeBytes
			entry.SizeHuman = formatBytesHuman(sizeBytes)
			if epoch > 0 {
				entry.Epoch = epoch
				entry.ModTime = time.Unix(epoch, 0).Format("2006-01-02 15:04:05")
			}
			files = append(files, entry)
		}
	}

	// Emparejar traceSCexception*.txt con vxExLg-* cuya diferencia de tiempo sea <= 180 segundos
	for i := range files {
		if files[i].Category != "TRACE_SC_EXCEPTION" || files[i].Epoch == 0 {
			continue
		}
		bestIdx := -1
		bestDiff := int64(181)
		for j := range files {
			if files[j].Category != "VXWORKS_EXCEPTION" || files[j].Epoch == 0 {
				continue
			}
			diff := int64(math.Abs(float64(files[i].Epoch - files[j].Epoch)))
			if diff < bestDiff {
				bestDiff = diff
				bestIdx = j
			}
		}
		if bestIdx >= 0 {
			files[i].PairedFile = files[bestIdx].Filename
			if files[bestIdx].PairedFile == "" {
				files[bestIdx].PairedFile = files[i].Filename
			}
		}
	}

	return files
}

// ParseVxWorksExceptionContent extrae registros, tarea fallida, stack trace y desensamblado de vxExLg-*.
func ParseVxWorksExceptionContent(content string) MRIVxWorksExceptionDetail {
	detail := MRIVxWorksExceptionDetail{
		StackTrace:     []MRIStackFrame{},
		Disassembly:    []string{},
		SuspendedTasks: []string{},
	}

	section := ""
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "Exception log file generated by:") {
			detail.GeneratedBy = strings.TrimSpace(strings.TrimPrefix(trimmed, "Exception log file generated by:"))
			continue
		}
		if strings.HasPrefix(trimmed, "Faulted Task Responsible For Exception:") {
			detail.FaultedTask = strings.TrimSpace(strings.TrimPrefix(trimmed, "Faulted Task Responsible For Exception:"))
			section = ""
			continue
		}
		if strings.HasPrefix(trimmed, "Exception Type:") {
			detail.ExceptionType = strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(trimmed, "Exception Type:")), ".")
			continue
		}
		if strings.HasPrefix(trimmed, "Exception Vector:") {
			detail.ExceptionVector = strings.TrimSpace(strings.TrimPrefix(trimmed, "Exception Vector:"))
			continue
		}
		if strings.HasPrefix(trimmed, "Exception Current Instruction Address (PC):") {
			detail.ProgramCounter = strings.TrimSpace(strings.TrimPrefix(trimmed, "Exception Current Instruction Address (PC):"))
			continue
		}
		if strings.HasPrefix(trimmed, "Machine State Register:") {
			detail.MachineStateReg = strings.TrimSpace(strings.TrimPrefix(trimmed, "Machine State Register:"))
			continue
		}
		if strings.HasPrefix(trimmed, "Data Access Register:") {
			detail.DataAccessReg = strings.TrimSpace(strings.TrimPrefix(trimmed, "Data Access Register:"))
			continue
		}
		if strings.HasPrefix(trimmed, "Condition Register:") {
			detail.ConditionReg = strings.TrimSpace(strings.TrimPrefix(trimmed, "Condition Register:"))
			continue
		}
		if strings.HasPrefix(trimmed, "Data Storage Interrupt Status Register:") {
			detail.DSISR = strings.TrimSpace(strings.TrimPrefix(trimmed, "Data Storage Interrupt Status Register:"))
			continue
		}

		// Detectar tareas en estado SUSPEND en el resumen de tareas
		if strings.Contains(line, "SUSPEND") && !strings.HasPrefix(trimmed, "NAME") {
			fields := strings.Fields(trimmed)
			if len(fields) >= 5 {
				detail.SuspendedTasks = append(detail.SuspendedTasks, fmt.Sprintf("%s (TID %s, PC 0x%s)", fields[0], fields[2], fields[5]))
			}
		}

		if strings.HasPrefix(trimmed, "Faulted Task Stack Trace:") {
			section = "STACK"
			continue
		}
		if strings.HasPrefix(trimmed, "Symbol table elements near the current PC:") {
			section = "SYMBOLS"
			continue
		}
		if strings.HasPrefix(trimmed, "Disassembly of code near the current PC:") {
			section = "DISASM"
			continue
		}

		if trimmed == "" {
			continue
		}

		switch section {
		case "STACK":
			if m := vxStackFrameRegex.FindStringSubmatch(trimmed); len(m) >= 5 {
				detail.StackTrace = append(detail.StackTrace, MRIStackFrame{
					Address:    "0x" + strings.TrimPrefix(m[1], "0x"),
					Symbol:     m[2],
					Offset:     m[3],
					CallTarget: strings.TrimSpace(m[4]),
					RawLine:    trimmed,
				})
			} else if len(detail.StackTrace) > 0 {
				section = ""
			}
		case "SYMBOLS":
			if detail.NearestSymbol == "" {
				if m := vxSymbolRegex.FindStringSubmatch(trimmed); len(m) >= 3 {
					detail.NearestSymbol = fmt.Sprintf("%s (%s)", m[2], m[1])
				}
			}
		case "DISASM":
			if len(detail.Disassembly) < 40 {
				detail.Disassembly = append(detail.Disassembly, line)
			}
		}
	}

	return detail
}

func isForensicErrorLine(lower string) bool {
	return strings.Contains(lower, "with error") ||
		strings.Contains(lower, "fault") ||
		strings.Contains(lower, "exception") ||
		strings.Contains(lower, "abort") ||
		strings.Contains(lower, "suspend") ||
		strings.Contains(lower, "fail") ||
		strings.Contains(lower, "timeout") ||
		strings.Contains(lower, "panic") ||
		strings.Contains(lower, "sigsegv")
}

// ParseTraceSCExceptionContent analiza un archivo traceSCexception*.txt o vxExLg-* con soporte de búsqueda forense
// por texto y filtrado por sección.
func ParseTraceSCExceptionContent(filename, content, searchQuery, sectionFilter string) MRICrashFileInspection {
	entry := ClassifyCrashFilename(filename)
	insp := MRICrashFileInspection{
		Filename:        entry.Filename,
		Category:        entry.Category,
		ErrorHighlights: []MRITraceMatchLine{},
		Sections:        []MRITraceSectionSummary{},
		SearchQuery:     strings.TrimSpace(searchQuery),
		SectionFilter:   strings.TrimSpace(sectionFilter),
		SearchMatches:   []MRITraceMatchLine{},
	}

	if entry.Category == "VXWORKS_EXCEPTION" {
		vx := ParseVxWorksExceptionContent(content)
		insp.VxWorksDetail = &vx
	}

	lowerQuery := strings.ToLower(insp.SearchQuery)
	lowerSectionFilter := strings.ToLower(insp.SectionFilter)

	currentSection := "Header"
	sectionOrder := []string{}
	sectionStats := make(map[string]*MRITraceSectionSummary)
	ensureSection := func(name string) *MRITraceSectionSummary {
		if s, ok := sectionStats[name]; ok {
			return s
		}
		s := &MRITraceSectionSummary{Name: name}
		sectionStats[name] = s
		sectionOrder = append(sectionOrder, name)
		return s
	}

	const (
		maxSearchMatches   = 250
		maxErrorHighlights = 80
		maxExcerptLines    = 140
	)
	var excerptLines []string

	scanner := bufio.NewScanner(strings.NewReader(content))
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if m := traceSectionRegex.FindStringSubmatch(trimmed); len(m) >= 2 {
			currentSection = strings.TrimSpace(m[1])
			ensureSection(currentSection)
			continue
		}

		if insp.TraceStartedAt == "" && strings.Contains(line, "Trace started at") {
			if m := traceStartRegex.FindStringSubmatch(line); len(m) >= 4 {
				insp.TraceStartedAt = strings.TrimSpace(m[1])
				insp.BoardTime = strings.TrimSpace(m[3]) + " s"
			}
		}

		sec := ensureSection(currentSection)
		if trimmed != "" {
			sec.LineCount++
		}

		lowerLine := strings.ToLower(line)
		isErr := trimmed != "" && isForensicErrorLine(lowerLine)
		if isErr {
			sec.ErrorCount++
			if len(insp.ErrorHighlights) < maxErrorHighlights {
				insp.ErrorHighlights = append(insp.ErrorHighlights, MRITraceMatchLine{
					LineNumber: lineNum,
					Section:    currentSection,
					Content:    trimmed,
					IsError:    true,
				})
			}
		}

		// Filtrado por sección y búsqueda forense
		sectionMatches := lowerSectionFilter == "" || strings.ToLower(currentSection) == lowerSectionFilter
		if sectionMatches && trimmed != "" {
			if lowerQuery != "" {
				if strings.Contains(lowerLine, lowerQuery) && len(insp.SearchMatches) < maxSearchMatches {
					insp.SearchMatches = append(insp.SearchMatches, MRITraceMatchLine{
						LineNumber: lineNum,
						Section:    currentSection,
						Content:    trimmed,
						IsError:    isErr,
					})
				}
			} else if lowerSectionFilter != "" && len(insp.SearchMatches) < maxSearchMatches {
				insp.SearchMatches = append(insp.SearchMatches, MRITraceMatchLine{
					LineNumber: lineNum,
					Section:    currentSection,
					Content:    trimmed,
					IsError:    isErr,
				})
			}
		}

		if len(excerptLines) < maxExcerptLines && trimmed != "" {
			excerptLines = append(excerptLines, line)
		}
	}

	insp.TotalLines = lineNum
	insp.RawExcerpt = strings.Join(excerptLines, "\n")

	for _, name := range sectionOrder {
		if s := sectionStats[name]; s != nil && (s.LineCount > 0 || entry.Category == "TRACE_SC_EXCEPTION") {
			insp.Sections = append(insp.Sections, *s)
		}
	}

	return insp
}

// ParseCoreDumpMetadata construye el perfil forense de un archivo binario core.<proc>.<sig>.<epoch>.<pid>.
func ParseCoreDumpMetadata(filename, fileCmdOut, stringsOut, searchQuery string) MRICrashFileInspection {
	entry := ClassifyCrashFilename(filename)
	detail := &MRICoreDumpDetail{
		ProcessName:      entry.ProcessName,
		Signal:           entry.Signal,
		SignalName:       entry.SignalName,
		PID:              entry.PID,
		CrashTime:        entry.ModTime,
		Epoch:            entry.Epoch,
		ELFInfo:          strings.TrimSpace(fileCmdOut),
		ExtractedStrings: []string{},
	}

	lowerQ := strings.ToLower(strings.TrimSpace(searchQuery))
	var matches []MRITraceMatchLine
	var highlights []MRITraceMatchLine
	seen := make(map[string]bool)

	lineNum := 0
	scanner := bufio.NewScanner(strings.NewReader(stringsOut))
	for scanner.Scan() {
		lineNum++
		trimmed := strings.TrimSpace(scanner.Text())
		if len(trimmed) < 4 || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		if len(detail.ExtractedStrings) < 120 {
			detail.ExtractedStrings = append(detail.ExtractedStrings, trimmed)
		}

		lower := strings.ToLower(trimmed)
		isErr := isForensicErrorLine(lower)
		if isErr && len(highlights) < 40 {
			highlights = append(highlights, MRITraceMatchLine{
				LineNumber: lineNum,
				Section:    "ELF Strings",
				Content:    trimmed,
				IsError:    true,
			})
		}
		if lowerQ != "" && strings.Contains(lower, lowerQ) && len(matches) < 100 {
			matches = append(matches, MRITraceMatchLine{
				LineNumber: lineNum,
				Section:    "ELF Strings",
				Content:    trimmed,
				IsError:    isErr,
			})
		}
	}

	return MRICrashFileInspection{
		Filename:        entry.Filename,
		Category:        "CORE_DUMP",
		TotalLines:      len(detail.ExtractedStrings),
		ErrorHighlights: highlights,
		CoreDumpInfo:    detail,
		SearchQuery:     strings.TrimSpace(searchQuery),
		SearchMatches:   matches,
		RawExcerpt:      strings.TrimSpace(fileCmdOut),
	}
}
