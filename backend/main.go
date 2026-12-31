package main

import (
	"log"
	"net/http"

	"mitfv2/config"
	"mitfv2/internal/database"
	"mitfv2/internal/handlers"
	"mitfv2/internal/sshclient"
	"mitfv2/models"
	"mitfv2/services"
)

func main() {
	config.LoadConfig()

	dbRepo, err := database.InitDB()
	if err != nil {
		log.Printf("[DB WARNING] No se pudo inicializar PostgreSQL: %v (el sistema funcionará con variables locales)", err)
	}

	sshClient := sshclient.NewSSHClient()

	// Configurar repositorio ATREC y Field Service (US-18..US-20) con PostgreSQL o fallback en memoria
	var atrecRepo database.ATRECRepository
	var fieldRepo database.FieldServiceRepository
	if dbRepo != nil && dbRepo.GetDB() != nil {
		atrecRepo = database.NewPostgresATRECRepository(dbRepo.GetDB())
		fieldRepo = database.NewPostgresFieldServiceRepository(dbRepo.GetDB())
		log.Println("[ATREC] Repositorio ATREC persistente en PostgreSQL activo")
		log.Println("[FIELD SERVICE] Repositorio RBAC, Activos, Evidencias y Auditoría en PostgreSQL activo")
	} else {
		atrecRepo = database.NewMemoryATRECRepository()
		fieldRepo = database.NewMemoryFieldServiceRepository()
		log.Println("[ATREC WARNING] Usando repositorio ATREC en memoria (fallback sin PostgreSQL)")
		log.Println("[FIELD SERVICE WARNING] Usando repositorio RBAC/Activos/Evidencias en memoria (fallback sin PostgreSQL)")
	}

	attStorage, err := services.NewAttachmentStorage(config.AttachmentsStorageDir, config.AttachmentsMaxBytes)
	if err != nil {
		log.Fatalf("[FATAL] No se pudo inicializar almacenamiento privado de evidencias: %v", err)
	}

	logHandler := handlers.NewLogHandler(sshClient, dbRepo)
	hardwareHandler := handlers.NewHardwareHandler(sshClient, dbRepo)
	mriHandler := handlers.NewMRIHandler(sshClient, dbRepo)
	atrecHandler := handlers.NewATRECHandler(atrecRepo)
	configHandler := handlers.NewConfigHandler(dbRepo)
	authHandler := handlers.NewAuthHandler(fieldRepo)
	assetsHandler := handlers.NewAssetsHandler(fieldRepo, authHandler)
	attachmentsHandler := handlers.NewAttachmentsHandler(fieldRepo, attStorage, authHandler)
	ticketsHandler := handlers.NewTicketsHandler(fieldRepo, authHandler)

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
		w.Write([]byte(`{"service":"MITFV2 Multi-Modality SSH Linux Log Reader & Medical Diagnostic API (CT99 & MRI GE LX/Mx)","version":"2.5.0","multi_server_supported":true,"modalities":["CT","MRI"],"query_param":"?server_id=<id>","endpoints":{"health":"/api/health?server_id=1","ssh_test":"/api/ssh/test?server_id=1","configs":"GET,POST /api/v1/configs","active_config":"GET /api/v1/configs/active","config_by_id":"GET,PUT,DELETE /api/v1/configs/:id","activate_config":"POST /api/v1/configs/:id/activate","ls":"/api/ls?server_id=1&path=<subpath>","logs_filtered":"GET /api/logs?server_id=1&severity=<level>&host=<host>&search=<text>&device=<dev>&date=<date>&page=<n>&limit=<n>","log_sync_status":"GET /api/v1/logs/sync-status?server_id=1","ct_hardware_summary":"GET /api/v1/hardware/summary?server_id=1","ct_tube_health":"GET /api/v1/hardware/tube-health?server_id=1","ct_tube_warmup":"GET /api/v1/hardware/tube-warmup?server_id=1&limit=50","ct_gantry_stats":"GET /api/v1/hardware/gantry-stats?server_id=1","mri_summary":"GET /api/v1/mri/summary?server_id=2","mri_thermal":"GET /api/v1/mri/thermal?server_id=2&lines=100","mri_prescan":"GET /api/v1/mri/prescan?server_id=2","mri_sessions":"GET /api/v1/mri/sessions?server_id=2&lines=2000","mri_coils":"GET /api/v1/mri/coils?server_id=2","mri_epic_errors":"GET /api/v1/mri/epic-errors?server_id=2","mri_noise_monitor":"GET /api/v1/mri/noise-monitor?server_id=2","mri_remote_service":"GET /api/v1/mri/remote-service?server_id=2","mri_storage_ims":"GET /api/v1/mri/storage-ims?server_id=2","mri_vxworks_crashes":"GET /api/v1/mri/vxworks-crashes?server_id=2","atrec_tickets":"GET,POST /api/v1/atrec/tickets (?status=OPEN)"}}` + "\n"))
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

	// Endpoints para listar archivos y leer archivos individuales (soportan ?server_id=X)
	mux.HandleFunc("/api/logs/files", logHandler.ListLogsHandler)
	mux.HandleFunc("/api/logs/read", logHandler.ReadLogHandler)
	mux.HandleFunc("/api/logs/stream", logHandler.StreamLogHandler)
	mux.HandleFunc("/api/v1/logs/sync-status", logHandler.SyncStatusHandler)
	mux.HandleFunc("/api/logs/sync-status", logHandler.SyncStatusHandler)

	// ==============================================================
	// Endpoints V1: Módulo Tomógrafo CT (GE CT99, soportan ?server_id=X)
	// ==============================================================
	mux.HandleFunc("/api/v1/hardware/tube-health", hardwareHandler.TubeHealthHandler)
	mux.HandleFunc("/api/v1/hardware/tube-warmup", hardwareHandler.TubeWarmupHandler)
	mux.HandleFunc("/api/v1/hardware/warmup-routines", hardwareHandler.TubeWarmupHandler)
	mux.HandleFunc("/api/hardware/tube-warmup", hardwareHandler.TubeWarmupHandler)
	mux.HandleFunc("/api/v1/hardware/gantry-stats", hardwareHandler.GantryStatsHandler)
	mux.HandleFunc("/api/v1/hardware/summary", hardwareHandler.HardwareSummaryHandler)
	mux.HandleFunc("/api/v1/ct/diagnostics/summary", hardwareHandler.CTDiagnosticsSummaryHandler)
	mux.HandleFunc("/api/ct/diagnostics/summary", hardwareHandler.CTDiagnosticsSummaryHandler)
	mux.HandleFunc("/api/v1/ct/diagnostics/references", hardwareHandler.CTManualReferencesHandler)
	mux.HandleFunc("/api/ct/diagnostics/references", hardwareHandler.CTManualReferencesHandler)
	mux.HandleFunc("/api/v1/hardware/snapshots", hardwareHandler.SnapshotsHandler)
	mux.HandleFunc("/api/hardware/snapshots", hardwareHandler.SnapshotsHandler)
	mux.HandleFunc("/api/v1/hardware/interactive-map", hardwareHandler.InteractiveMapHandler)
	mux.HandleFunc("/api/hardware/interactive-map", hardwareHandler.InteractiveMapHandler)
	mux.HandleFunc("/api/v1/alerts/events", hardwareHandler.TSMAlertsEventsHandler)
	mux.HandleFunc("/api/v1/alerts/tsm/", hardwareHandler.TSMAlertsBySubsystemHandler)
	mux.HandleFunc("/api/v1/logs/jedi-can", hardwareHandler.JediCanLogsHandler)
	mux.HandleFunc("/api/v1/logs/das-errors", hardwareHandler.DasErrorsLogsHandler)

	// ==============================================================
	// Endpoints V1: Módulo Resonador Magnético MRI GE 1.5T LX/Mx (soportan ?server_id=X)
	// ==============================================================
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
	mux.HandleFunc("/api/v1/mri/autotable", mriHandler.AutoTableHandler)
	mux.HandleFunc("/api/mri/autotable", mriHandler.AutoTableHandler)
	mux.HandleFunc("/api/v1/mri/hardware-magnet", mriHandler.HardwareMagnetHandler)
	mux.HandleFunc("/api/mri/hardware-magnet", mriHandler.HardwareMagnetHandler)
	mux.HandleFunc("/api/v1/mri/crashes", mriHandler.CrashesOverviewHandler)
	mux.HandleFunc("/api/mri/crashes", mriHandler.CrashesOverviewHandler)
	mux.HandleFunc("/api/v1/mri/crashes/inspect", mriHandler.CrashInspectHandler)
	mux.HandleFunc("/api/mri/crashes/inspect", mriHandler.CrashInspectHandler)

	// ==============================================================
	// Endpoints V1: Módulo ATREC (Bitácora de Mantenimiento y QA)
	// ==============================================================
	mux.HandleFunc("/api/v1/atrec/tickets", atrecHandler.TicketsRouter)
	mux.HandleFunc("/api/v1/atrec/tickets/", atrecHandler.TicketsRouter)
	mux.HandleFunc("/api/atrec/tickets", atrecHandler.TicketsRouter)
	mux.HandleFunc("/api/atrec/tickets/", atrecHandler.TicketsRouter)

	// ==============================================================
	// Endpoints V1: Autenticación Real, RBAC (6 roles), Activos y Evidencias Privadas (US-18..US-20)
	// ==============================================================
	mux.HandleFunc("/api/v1/auth/login", authHandler.LoginHandler)
	mux.HandleFunc("/api/v1/auth/logout", authHandler.RequireAuth(authHandler.LogoutHandler))
	mux.HandleFunc("/api/v1/auth/logout-all", authHandler.RequireAuth(authHandler.LogoutAllHandler))
	mux.HandleFunc("/api/v1/auth/me", authHandler.RequireAuth(authHandler.MeHandler))
	mux.HandleFunc("/api/v1/auth/rbac-matrix", authHandler.RequirePermission(models.PermUsersManage, authHandler.RBACMatrixHandler))
	mux.HandleFunc("/api/v1/users", authHandler.UsersRouter)
	mux.HandleFunc("/api/v1/users/", authHandler.UsersRouter)
	mux.HandleFunc("/api/v1/audit-events", authHandler.RequirePermission(models.PermAuditRead, authHandler.AuditEventsHandler))

	mux.HandleFunc("/api/v1/assets", assetsHandler.AssetsRouter)
	mux.HandleFunc("/api/v1/assets/", assetsHandler.AssetsRouter)
	mux.HandleFunc("/api/assets", assetsHandler.AssetsRouter)
	mux.HandleFunc("/api/assets/", assetsHandler.AssetsRouter)

	mux.HandleFunc("/api/v1/attachments", attachmentsHandler.AttachmentsRouter)
	mux.HandleFunc("/api/v1/attachments/", attachmentsHandler.AttachmentsRouter)
	mux.HandleFunc("/api/attachments", attachmentsHandler.AttachmentsRouter)
	mux.HandleFunc("/api/attachments/", attachmentsHandler.AttachmentsRouter)
	mux.HandleFunc("/attachments", attachmentsHandler.AttachmentsRouter)
	mux.HandleFunc("/attachments/", attachmentsHandler.AttachmentsRouter)

	// ==============================================================
	// Endpoints V1: Gestión Unificada de OT y Avances Rápidos (US-21..US-22)
	// ==============================================================
	mux.HandleFunc("/api/v1/tickets", ticketsHandler.TicketsRouter)
	mux.HandleFunc("/api/v1/tickets/", ticketsHandler.TicketsRouter)
	mux.HandleFunc("/api/tickets", ticketsHandler.TicketsRouter)
	mux.HandleFunc("/api/tickets/", ticketsHandler.TicketsRouter)
	mux.HandleFunc("/tickets", ticketsHandler.TicketsRouter)
	mux.HandleFunc("/tickets/", ticketsHandler.TicketsRouter)
	mux.HandleFunc("/api/v1/interventions/recent", authHandler.RequireAuth(ticketsHandler.RecentInterventionsHandler))
	mux.HandleFunc("/api/v1/escalations", ticketsHandler.EscalationsRouter)
	mux.HandleFunc("/api/v1/escalations/", ticketsHandler.EscalationsRouter)
	mux.HandleFunc("/api/escalations", ticketsHandler.EscalationsRouter)
	mux.HandleFunc("/api/escalations/", ticketsHandler.EscalationsRouter)
	mux.HandleFunc("/api/v1/consultations", ticketsHandler.ConsultationsRouter)
	mux.HandleFunc("/api/v1/consultations/", ticketsHandler.ConsultationsRouter)
	mux.HandleFunc("/api/consultations", ticketsHandler.ConsultationsRouter)
	mux.HandleFunc("/api/consultations/", ticketsHandler.ConsultationsRouter)
	mux.HandleFunc("/consultations", ticketsHandler.ConsultationsRouter)
	mux.HandleFunc("/consultations/", ticketsHandler.ConsultationsRouter)
	mux.HandleFunc("/api/v1/decisions", ticketsHandler.DecisionsRouter)
	mux.HandleFunc("/api/v1/decisions/", ticketsHandler.DecisionsRouter)
	mux.HandleFunc("/api/decisions", ticketsHandler.DecisionsRouter)
	mux.HandleFunc("/api/decisions/", ticketsHandler.DecisionsRouter)
	mux.HandleFunc("/decisions", ticketsHandler.DecisionsRouter)
	mux.HandleFunc("/decisions/", ticketsHandler.DecisionsRouter)
	mux.HandleFunc("/api/v1/decisiones", ticketsHandler.DecisionsRouter)
	mux.HandleFunc("/api/v1/decisiones/", ticketsHandler.DecisionsRouter)
	mux.HandleFunc("/api/v1/notifications", ticketsHandler.NotificationsRouter)
	mux.HandleFunc("/api/v1/notifications/", ticketsHandler.NotificationsRouter)
	mux.HandleFunc("/api/v1/management/dashboard", authHandler.RequirePermission(models.PermDecisionsDelegate, ticketsHandler.ManagementDashboardHandler))
	mux.HandleFunc("/api/v1/guides", ticketsHandler.GuidesRouter)
	mux.HandleFunc("/api/v1/guides/", ticketsHandler.GuidesRouter)
	mux.HandleFunc("/api/guides", ticketsHandler.GuidesRouter)
	mux.HandleFunc("/api/guides/", ticketsHandler.GuidesRouter)
	mux.HandleFunc("/api/v1/guias", ticketsHandler.GuidesRouter)
	mux.HandleFunc("/api/v1/guias/", ticketsHandler.GuidesRouter)
	mux.HandleFunc("/guides", ticketsHandler.GuidesRouter)
	mux.HandleFunc("/guides/", ticketsHandler.GuidesRouter)

	// Aplicar middleware CORS
	serverHandler := handlers.CORSMiddleware(mux)

	// Iniciar servidor HTTP
	log.Printf("==========================================================")
	log.Printf(" Backend MITFV2 Multi-Modality (CT & MRI) iniciado en http://localhost%s", config.ServerPort)
	log.Printf(" API Health:           http://localhost%s/api/health", config.ServerPort)
	log.Printf(" API CRUD Configs:     http://localhost%s/api/v1/configs", config.ServerPort)
	log.Printf(" API MRI 1.5T Summary: http://localhost%s/api/v1/mri/summary", config.ServerPort)
	log.Printf(" API MRI Thermal:      http://localhost%s/api/v1/mri/thermal", config.ServerPort)
	log.Printf(" API MRI Prescan:      http://localhost%s/api/v1/mri/prescan", config.ServerPort)
	log.Printf(" API CT Summary:       http://localhost%s/api/v1/hardware/summary", config.ServerPort)
	log.Printf("==========================================================")

	if err := http.ListenAndServe(config.ServerPort, serverHandler); err != nil {
		log.Fatalf("[FATAL] Error en el servidor HTTP: %v", err)
	}
}
