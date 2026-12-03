package services

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"mitfv2/internal/parser"
	"mitfv2/internal/sshclient"
)

var safeCrashFilenameRegex = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func validateCrashFilename(name string) (string, error) {
	base := filepath.Base(strings.TrimSpace(name))
	if base == "" || base != strings.TrimSpace(name) || !safeCrashFilenameRegex.MatchString(base) {
		return "", fmt.Errorf("nombre de archivo de excepción inválido: %q", name)
	}
	if !strings.HasPrefix(base, "traceSCexception") &&
		!strings.HasPrefix(base, "vxExLg-") &&
		!strings.HasPrefix(base, "core.") {
		return "", fmt.Errorf("archivo no permitido para inspección forense: %q", base)
	}
	return base, nil
}

// GetCrashOverview lista todos los archivos traceSCexception*.txt, vxExLg-* y core.* del resonador,
// calcula KPIs forenses y pre-analiza la excepción VxWorks más reciente.
func (s *MRIService) GetCrashOverview(client *sshclient.SSHClient) (*parser.MRICrashSummaryResponse, error) {
	var statOutput string

	if client != nil {
		remoteDir := strings.TrimRight(client.GetTarget().RemoteLogPath, "/")
		if remoteDir == "" {
			remoteDir = "."
		}
		cmd := fmt.Sprintf(
			"stat -c '%%Y|%%s|%%n' %s/traceSCexception* %s/core.* %s/vxExLg-* 2>/dev/null | sort -t '|' -k1,1nr",
			remoteDir, remoteDir, remoteDir,
		)
		if out, err := client.ExecuteCommand(cmd); err == nil && strings.TrimSpace(out) != "" {
			statOutput = out
		}
	}

	var files []parser.MRICrashFileEntry
	if statOutput != "" {
		files = parser.ParseCrashStatListing(statOutput)
	} else {
		// Fallback local para desarrollo/testing
		localDir := "/home/alvaro/Downloads/LOGS/resonador/log"
		if entries, err := os.ReadDir(localDir); err == nil {
			var lines []string
			for _, e := range entries {
				name := e.Name()
				if strings.HasPrefix(name, "traceSCexception") || strings.HasPrefix(name, "vxExLg-") || strings.HasPrefix(name, "core.") {
					if info, err := e.Info(); err == nil {
						lines = append(lines, fmt.Sprintf("%d|%d|%s", info.ModTime().Unix(), info.Size(), name))
					}
				}
			}
			files = parser.ParseCrashStatListing(strings.Join(lines, "\n"))
			sort.Slice(files, func(i, j int) bool {
				return files[i].Epoch > files[j].Epoch
			})
		}
	}

	resp := &parser.MRICrashSummaryResponse{
		TotalFiles: len(files),
		Files:      files,
	}
	if resp.Files == nil {
		resp.Files = []parser.MRICrashFileEntry{}
	}

	var latestVxFile string
	for _, f := range files {
		switch f.Category {
		case "TRACE_SC_EXCEPTION":
			resp.TraceSCExceptionsCount++
		case "VXWORKS_EXCEPTION":
			resp.VxWorksExceptionsCount++
			if latestVxFile == "" {
				latestVxFile = f.Filename
			}
		case "CORE_DUMP":
			resp.CoreDumpsCount++
		}
		if resp.LatestCrashTime == "" && f.ModTime != "" {
			resp.LatestCrashTime = f.ModTime
		}
	}

	// Pre-analizar la excepción VxWorks más reciente para mostrar firma de fallo en los KPIs
	if latestVxFile != "" {
		if content, err := s.readRemoteOrLocalFile(client, latestVxFile, 0); err == nil && strings.TrimSpace(content) != "" {
			detail := parser.ParseVxWorksExceptionContent(content)
			resp.RecentVxWorksPreview = &detail
			resp.TopFaultedTask = detail.FaultedTask
			resp.TopExceptionType = detail.ExceptionType
			resp.TopNearestSymbol = detail.NearestSymbol
		}
	}

	return resp, nil
}

// InspectCrashFile realiza el análisis forense y búsqueda de stack traces sobre un archivo específico.
func (s *MRIService) InspectCrashFile(client *sshclient.SSHClient, filename, query, section string) (*parser.MRICrashFileInspection, error) {
	safeName, err := validateCrashFilename(filename)
	if err != nil {
		return nil, err
	}

	entry := parser.ClassifyCrashFilename(safeName)

	// Manejo seguro de volcados binarios ELF core.* (sin volcar 9+ MB de binario crudo)
	if entry.Category == "CORE_DUMP" {
		var fileOut, stringsOut string
		if client != nil {
			remoteDir := strings.TrimRight(client.GetTarget().RemoteLogPath, "/")
			fullPath := safeName
			if remoteDir != "" {
				fullPath = remoteDir + "/" + safeName
			}
			fileOut, _ = client.ExecuteCommand(fmt.Sprintf("file '%s' 2>/dev/null", fullPath))
			stringsOut, _ = client.ExecuteCommand(fmt.Sprintf(
				"strings -n 8 '%s' 2>/dev/null | grep -iE 'dbw|terra|error|exception|fault|segv|signal|assert|panic|stack|corba|scan|prescan|client|server|dispatch|abort|thread|socket' | head -n 160",
				fullPath,
			))
		}
		insp := parser.ParseCoreDumpMetadata(safeName, fileOut, stringsOut, query)
		return &insp, nil
	}

	// Para traceSCexception*.txt y vxExLg-*: leer archivo de texto completo (ReadLogFile con lines=0 trunca a 500)
	var content string
	if client != nil {
		remoteDir := strings.TrimRight(client.GetTarget().RemoteLogPath, "/")
		fullPath := safeName
		if remoteDir != "" {
			fullPath = remoteDir + "/" + safeName
		}
		content, err = client.ExecuteCommand(fmt.Sprintf("cat '%s' 2>/dev/null", fullPath))
	}
	if err != nil || strings.TrimSpace(content) == "" {
		content, err = s.readRemoteOrLocalFile(client, safeName, 200000)
	}
	if err != nil {
		return nil, fmt.Errorf("error leyendo archivo de excepción %s: %w", safeName, err)
	}

	insp := parser.ParseTraceSCExceptionContent(safeName, content, query, section)
	return &insp, nil
}
