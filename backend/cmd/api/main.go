package main

import (
	"log"
	"net/http"

	"mitfv2/config"
	"mitfv2/internal/database"
	"mitfv2/internal/handlers"
	"mitfv2/internal/sshclient"
)

func main() {
	config.LoadConfig()

	dbRepo, err := database.InitDB()
	if err != nil {
		log.Printf("[DB WARNING] No se pudo inicializar PostgreSQL: %v (el sistema funcionará con variables locales)", err)
	}

	sshClient := sshclient.NewSSHClient()
	atrecRepo := database.NewMemoryATRECRepository()

	logHandler := handlers.NewLogHandler(sshClient, dbRepo)
	hardwareHandler := handlers.NewHardwareHandler(sshClient, dbRepo)
	mriHandler := handlers.NewMRIHandler(sshClient, dbRepo)
	atrecHandler := handlers.NewATRECHandler(atrecRepo)
	configHandler := handlers.NewConfigHandler(dbRepo)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/configs", configHandler.ConfigsRouter)
	mux.HandleFunc("/api/v1/configs/", configHandler.ConfigsRouter)
	mux.HandleFunc("/api/configs", configHandler.ConfigsRouter)
	mux.HandleFunc("/api/configs/", configHandler.ConfigsRouter)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"service":"MITFV2 Multi-Modality SSH Linux Log Reader & Medical Diagnostic API (CT99 & MRI GE LX/Mx)","version":"2.5.0","multi_server_supported":true,"modalities":["CT","MRI"],"query_param":"?server_id=<id>","endpoints":{"health":"/api/health?server_id=1","ssh_test":"/api/ssh/test?server_id=1","configs":"GET,POST /api/v1/configs","active_config":"GET /api/v1/configs/active","config_by_id":"GET,PUT,DELETE /api/v1/configs/:id","activate_config":"POST /api/v1/configs/:id/activate","ls":"/api/ls?server_id=1&path=<subpath>","logs_filtered":"GET /api/logs?server_id=1&severity=<level>&host=<host>&search=<text>&device=<dev>&date=<date>&page=<n>&limit=<n>","hardware_summary":"GET /api/v1/hardware/summary?server_id=1","mri_summary":"GET /api/v1/mri/summary?server_id=2","mri_thermal":"GET /api/v1/mri/thermal?server_id=2&lines=100","mri_prescan":"GET /api/v1/mri/prescan?server_id=2","mri_sessions":"GET /api/v1/mri/sessions?server_id=2&lines=2000","mri_coils":"GET /api/v1/mri/coils?server_id=2","mri_epic_errors":"GET /api/v1/mri/epic-errors?server_id=2","mri_noise_monitor":"GET /api/v1/mri/noise-monitor?server_id=2","mri_remote_service":"GET /api/v1/mri/remote-service?server_id=2","mri_storage_ims":"GET /api/v1/mri/storage-ims?server_id=2","mri_vxworks_crashes":"GET /api/v1/mri/vxworks-crashes?server_id=2"}}` + "\n"))
	})

	mux.HandleFunc("/api/health", logHandler.HealthHandler)
	mux.HandleFunc("/api/ssh/test", logHandler.TestSSHHandler)
	mux.HandleFunc("/api/ls", logHandler.LsHandler)
	mux.HandleFunc("/api/logs/ls", logHandler.LsHandler)

	// Endpoints de logs con Filtros y Paginación (Next.js compatible)
	mux.HandleFunc("/api/logs", logHandler.GetLogsHandler)
	mux.HandleFunc("/api/logs/gesys_ct99/parsed", logHandler.GetLogsHandler)
	mux.HandleFunc("/api/logs/gesys_ct99/json", logHandler.GetLogsHandler)
	mux.HandleFunc("/api/logs/gesys_ct99", logHandler.GesysCT99LogHandler)
	mux.HandleFunc("/api/logs/gesys-ct99", logHandler.GesysCT99LogHandler)
	mux.HandleFunc("/api/logs/gesys_ct99.log", logHandler.GesysCT99LogHandler)
	mux.HandleFunc("/api/parser/ct99", logHandler.ParseRawTextHandler)

	// Endpoints para listar archivos y leer archivos individuales
	mux.HandleFunc("/api/logs/files", logHandler.ListLogsHandler)
	mux.HandleFunc("/api/logs/read", logHandler.ReadLogHandler)
	mux.HandleFunc("/api/logs/stream", logHandler.StreamLogHandler)

	// Endpoints V1: Módulo Tomógrafo CT
	mux.HandleFunc("/api/v1/hardware/tube-health", hardwareHandler.TubeHealthHandler)
	mux.HandleFunc("/api/v1/hardware/gantry-stats", hardwareHandler.GantryStatsHandler)
	mux.HandleFunc("/api/v1/hardware/summary", hardwareHandler.HardwareSummaryHandler)
	mux.HandleFunc("/api/v1/hardware/interactive-map", hardwareHandler.InteractiveMapHandler)
	mux.HandleFunc("/api/hardware/interactive-map", hardwareHandler.InteractiveMapHandler)
	mux.HandleFunc("/api/v1/alerts/events", hardwareHandler.TSMAlertsEventsHandler)
	mux.HandleFunc("/api/v1/alerts/tsm/", hardwareHandler.TSMAlertsBySubsystemHandler)
	mux.HandleFunc("/api/v1/logs/jedi-can", hardwareHandler.JediCanLogsHandler)
	mux.HandleFunc("/api/v1/logs/das-errors", hardwareHandler.DasErrorsLogsHandler)

	// Endpoints V1: Módulo Resonador MRI GE 1.5T LX/Mx
	mux.HandleFunc("/api/v1/mri/summary", mriHandler.SummaryHandler)
	mux.HandleFunc("/api/mri/summary", mriHandler.SummaryHandler)
	mux.HandleFunc("/api/v1/mri/thermal", mriHandler.ThermalHandler)
	mux.HandleFunc("/api/mri/thermal", mriHandler.ThermalHandler)
	mux.HandleFunc("/api/v1/mri/prescan", mriHandler.PrescanHandler)
	mux.HandleFunc("/api/mri/prescan", mriHandler.PrescanHandler)
	mux.HandleFunc("/api/v1/mri/sessions", mriHandler.SessionsHandler)
	mux.HandleFunc("/api/mri/sessions", mriHandler.SessionsHandler)
	mux.HandleFunc("/api/v1/mri/coils", mriHandler.CoilsHandler)
	mux.HandleFunc("/api/mri/coils", mriHandler.CoilsHandler)
	mux.HandleFunc("/api/v1/mri/epic-errors", mriHandler.EPICSequenceErrorsHandler)
	mux.HandleFunc("/api/mri/epic-errors", mriHandler.EPICSequenceErrorsHandler)
	mux.HandleFunc("/api/v1/mri/noise-monitor", mriHandler.NoiseMonitorHandler)
	mux.HandleFunc("/api/mri/noise-monitor", mriHandler.NoiseMonitorHandler)
	mux.HandleFunc("/api/v1/mri/remote-service", mriHandler.RemoteServiceHandler)
	mux.HandleFunc("/api/mri/remote-service", mriHandler.RemoteServiceHandler)
	mux.HandleFunc("/api/v1/mri/storage-ims", mriHandler.StorageIMSHandler)
	mux.HandleFunc("/api/mri/storage-ims", mriHandler.StorageIMSHandler)
	mux.HandleFunc("/api/v1/mri/vxworks-crashes", mriHandler.VxWorksCrashesHandler)
	mux.HandleFunc("/api/mri/vxworks-crashes", mriHandler.VxWorksCrashesHandler)

	// Endpoints V1: Módulo ATREC
	mux.HandleFunc("/api/v1/atrec/tickets", atrecHandler.TicketsRouter)
	mux.HandleFunc("/api/v1/atrec/tickets/", atrecHandler.TicketsRouter)
	mux.HandleFunc("/api/atrec/tickets", atrecHandler.TicketsRouter)
	mux.HandleFunc("/api/atrec/tickets/", atrecHandler.TicketsRouter)

	serverHandler := handlers.CORSMiddleware(mux)

	log.Printf("==========================================================")
	log.Printf(" Backend MITFV2 Multi-Modality iniciado en http://localhost%s", config.ServerPort)
	log.Printf(" API Health:           http://localhost%s/api/health", config.ServerPort)
	log.Printf(" API MRI 1.5T Summary: http://localhost%s/api/v1/mri/summary", config.ServerPort)
	log.Printf(" Servidor Linux Base:  %s@%s:%d", config.SSHUser, config.SSHHost, config.SSHPort)
	log.Printf("==========================================================")

	if err := http.ListenAndServe(config.ServerPort, serverHandler); err != nil {
		log.Fatalf("Error crítico al iniciar el servidor HTTP: %v", err)
	}
}
