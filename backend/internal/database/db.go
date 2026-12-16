package database

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"mitfv2/config"

	_ "github.com/lib/pq"
)

// ServerConfig representa la configuración de conexión SSH y logs persistida en PostgreSQL.
type ServerConfig struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	SSHHost          string    `json:"ssh_host"`
	SSHPort          int       `json:"ssh_port"`
	SSHUser          string    `json:"ssh_user"`
	SSHPassword      string    `json:"ssh_password"`
	SSHKeyPath       string    `json:"ssh_key_path"`
	SSHKeyPassphrase string    `json:"ssh_key_passphrase"`
	SSHMode          string    `json:"ssh_mode"`
	RemoteLogPath    string    `json:"remote_log_path"`
	ServerPort       string    `json:"server_port"`
	Modality         string    `json:"modality"` // "CT" (Tomógrafo) o "MRI" (Resonador)
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// DBRepository gestiona las operaciones CRUD en la base de datos PostgreSQL.
type DBRepository struct {
	db *sql.DB
}

var (
	globalRepo   *DBRepository
	globalRepoMu sync.RWMutex
)

// SetGlobalRepository asigna la instancia global de repositorio.
func SetGlobalRepository(repo *DBRepository) {
	globalRepoMu.Lock()
	defer globalRepoMu.Unlock()
	globalRepo = repo
}

// GetRepository devuelve la instancia global o intenta reconectar a PostgreSQL si no está conectada.
func GetRepository() *DBRepository {
	globalRepoMu.RLock()
	if globalRepo != nil && globalRepo.db != nil {
		if err := globalRepo.db.Ping(); err == nil {
			globalRepoMu.RUnlock()
			return globalRepo
		}
	}
	globalRepoMu.RUnlock()

	globalRepoMu.Lock()
	defer globalRepoMu.Unlock()

	if globalRepo != nil && globalRepo.db != nil {
		if err := globalRepo.db.Ping(); err == nil {
			return globalRepo
		}
	}

	repo, err := InitDB()
	if err == nil && repo != nil {
		globalRepo = repo
		return repo
	}

	return globalRepo
}

// NewDBRepository crea un nuevo repositorio de base de datos.
func NewDBRepository(db *sql.DB) *DBRepository {
	return &DBRepository{db: db}
}

// GetDB retorna la instancia subyacente de *sql.DB.
func (r *DBRepository) GetDB() *sql.DB {
	return r.db
}

// InitDB inicializa la conexión con PostgreSQL, ejecuta las migraciones y siembra los valores iniciales.
func InitDB() (*DBRepository, error) {
	dsn := config.GetDSN()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("error al abrir conexión PostgreSQL: %w", err)
	}

	db.SetMaxOpenConns(15)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(10 * time.Minute)

	if err := db.Ping(); err != nil {
		// Intento alternativo sin contraseña si falló con contraseña por default trust
		altDSN := fmt.Sprintf("postgres://%s@%s:%d/%s?sslmode=%s", config.DBUser, config.DBHost, config.DBPort, config.DBName, config.DBSSLMode)
		if altDB, altErr := sql.Open("postgres", altDSN); altErr == nil && altDB.Ping() == nil {
			db = altDB
		} else {
			return nil, fmt.Errorf("no se pudo conectar a PostgreSQL (%s): %w", dsn, err)
		}
	}

	repo := NewDBRepository(db)

	if err := repo.migrate(); err != nil {
		return nil, fmt.Errorf("error ejecutando migración: %w", err)
	}

	if err := repo.seedInitialConfig(); err != nil {
		log.Printf("[DB WARNING] Error al sembrar configuración inicial: %v", err)
	}

	log.Printf("[DB SUCCESS] Conexión y tablas de PostgreSQL verificadas exitosamente")
	globalRepoMu.Lock()
	globalRepo = repo
	globalRepoMu.Unlock()
	return repo, nil
}

// migrate asegura que todas las tablas existan en PostgreSQL con sus índices.
func (r *DBRepository) migrate() error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("SELECT pg_advisory_xact_lock(7429124)"); err != nil {
		return err
	}

	query := `
	CREATE TABLE IF NOT EXISTS server_configs (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL DEFAULT 'Servidor Principal',
		ssh_host VARCHAR(255) NOT NULL,
		ssh_port INTEGER NOT NULL DEFAULT 22,
		ssh_user VARCHAR(100) NOT NULL,
		ssh_password VARCHAR(255) DEFAULT '',
		ssh_key_path VARCHAR(500) DEFAULT '',
		ssh_key_passphrase VARCHAR(255) DEFAULT '',
		ssh_mode VARCHAR(50) NOT NULL DEFAULT 'standard',
		remote_log_path VARCHAR(500) NOT NULL DEFAULT '/home/server/log',
		server_port VARCHAR(50) NOT NULL DEFAULT ':8080',
		modality VARCHAR(50) NOT NULL DEFAULT 'CT',
		is_active BOOLEAN NOT NULL DEFAULT true,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_server_configs_is_active ON server_configs(is_active);

	-- Asegurar que las columnas existan si la tabla fue creada previamente
	ALTER TABLE server_configs ADD COLUMN IF NOT EXISTS ssh_mode VARCHAR(50) NOT NULL DEFAULT 'standard';
	ALTER TABLE server_configs ADD COLUMN IF NOT EXISTS modality VARCHAR(50) NOT NULL DEFAULT 'CT';

	CREATE TABLE IF NOT EXISTS atrec_tickets (
		ticket_id VARCHAR(50) PRIMARY KEY,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		tsm_subsystem_id INTEGER NOT NULL,
		severity VARCHAR(50) NOT NULL,
		source_error_code VARCHAR(100) DEFAULT '',
		description TEXT NOT NULL,
		assigned_technician VARCHAR(200) NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'OPEN',
		z_alignment_passed BOOLEAN NOT NULL DEFAULT false,
		phantom_iq_passed BOOLEAN NOT NULL DEFAULT false,
		detector_flatfield_calibrated BOOLEAN NOT NULL DEFAULT false,
		qa_sign_off_by VARCHAR(200) DEFAULT '',
		resolution_type VARCHAR(100) DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_atrec_tickets_status ON atrec_tickets(status);

	-- Tabla de logs parseados de gesys_ct99.log
	CREATE TABLE IF NOT EXISTS parsed_logs (
		id BIGSERIAL PRIMARY KEY,
		server_id BIGINT NOT NULL DEFAULT 1,
		sr_id VARCHAR(100) NOT NULL,
		log_date VARCHAR(100) DEFAULT '',
		log_timestamp TIMESTAMP WITH TIME ZONE,
		epoch BIGINT DEFAULT 0,
		ermes_code VARCHAR(100) DEFAULT '',
		severity_code INTEGER DEFAULT 1,
		severity VARCHAR(50) DEFAULT 'Info',
		host VARCHAR(100) DEFAULT '',
		process VARCHAR(150) DEFAULT '',
		source_file VARCHAR(255) DEFAULT '',
		device VARCHAR(150) DEFAULT '',
		serial_number VARCHAR(100) DEFAULT '',
		tube_health_index VARCHAR(50) DEFAULT '',
		tube_heat_load VARCHAR(50) DEFAULT '',
		accumulated_scans VARCHAR(50) DEFAULT '',
		total_slice_count VARCHAR(50) DEFAULT '',
		mas_accumulated VARCHAR(50) DEFAULT '',
		gantry_revolutions VARCHAR(50) DEFAULT '',
		tube_temperature VARCHAR(50) DEFAULT '',
		message TEXT DEFAULT '',
		saved_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_parsed_logs_server_sr_epoch UNIQUE (server_id, sr_id, epoch)
	);
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_server ON parsed_logs(server_id);
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_severity ON parsed_logs(severity_code);
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_host ON parsed_logs(host);
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_epoch ON parsed_logs(epoch DESC);

	-- Columnas de trazabilidad forense, contexto clínico y clasificación en 4 categorías (US-01..US-03)
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS source_filename VARCHAR(255) DEFAULT '';
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS file_sha256 VARCHAR(64) DEFAULT '';
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS line_start INTEGER DEFAULT 0;
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS line_end INTEGER DEFAULT 0;
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS byte_offset BIGINT DEFAULT 0;
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS event_seq INTEGER DEFAULT 0;
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS exception_class VARCHAR(100) DEFAULT '';
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS original_severity VARCHAR(100) DEFAULT '';
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS alarm_category VARCHAR(30) DEFAULT 'INFO';
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS exam_series_scan VARCHAR(60) DEFAULT '';
	ALTER TABLE parsed_logs ADD COLUMN IF NOT EXISTS channel VARCHAR(30) DEFAULT '';
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_alarm_category ON parsed_logs(alarm_category);
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_exam_series_scan ON parsed_logs(exam_series_scan);
	-- Índices compuestos US-16 para acelerar almacenamiento condicional y consultas filtradas
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_server_epoch ON parsed_logs(server_id, epoch DESC);
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_server_ermes ON parsed_logs(server_id, ermes_code);
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_server_cat_epoch ON parsed_logs(server_id, alarm_category, epoch DESC);
	CREATE INDEX IF NOT EXISTS idx_parsed_logs_server_sha256 ON parsed_logs(server_id, file_sha256);

	-- Tabla de rutinas de calentamiento parseadas
	CREATE TABLE IF NOT EXISTS parsed_tube_warmup (
		id BIGSERIAL PRIMARY KEY,
		server_id BIGINT NOT NULL DEFAULT 1,
		routine_type VARCHAR(100) NOT NULL,
		status VARCHAR(50) NOT NULL,
		start_time TIMESTAMP WITH TIME ZONE,
		start_epoch BIGINT NOT NULL,
		end_time TIMESTAMP WITH TIME ZONE,
		end_epoch BIGINT DEFAULT 0,
		duration_seconds INTEGER DEFAULT 0,
		initial_temp_celsius DOUBLE PRECISION DEFAULT 0,
		final_temp_celsius DOUBLE PRECISION DEFAULT 0,
		temp_rise_celsius DOUBLE PRECISION DEFAULT 0,
		process VARCHAR(150) DEFAULT '',
		start_ermes_code VARCHAR(100) DEFAULT '',
		end_ermes_code VARCHAR(100) DEFAULT '',
		start_sr_id VARCHAR(50) DEFAULT '',
		end_sr_id VARCHAR(50) DEFAULT '',
		details TEXT DEFAULT '',
		saved_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_parsed_tube_warmup UNIQUE (server_id, routine_type, start_epoch)
	);
	CREATE INDEX IF NOT EXISTS idx_parsed_warmup_server ON parsed_tube_warmup(server_id);

	-- Tabla de tramas CAN bus (jedi_can_at_error.log)
	CREATE TABLE IF NOT EXISTS parsed_can_frames (
		id BIGSERIAL PRIMARY KEY,
		server_id BIGINT NOT NULL DEFAULT 1,
		timestamp_ms BIGINT NOT NULL,
		direction VARCHAR(10) NOT NULL,
		can_id VARCHAR(50) NOT NULL,
		dlc INTEGER NOT NULL DEFAULT 0,
		payload TEXT DEFAULT '',
		is_heartbeat BOOLEAN DEFAULT false,
		subsystem_id INTEGER NOT NULL DEFAULT 1,
		saved_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_parsed_can_frame UNIQUE (server_id, timestamp_ms, can_id, direction)
	);
	CREATE INDEX IF NOT EXISTS idx_parsed_can_server ON parsed_can_frames(server_id);
	CREATE INDEX IF NOT EXISTS idx_parsed_can_id ON parsed_can_frames(can_id);

	-- Tabla de instantáneas históricas de telemetría de hardware
	CREATE TABLE IF NOT EXISTS hardware_telemetry_snapshots (
		id BIGSERIAL PRIMARY KEY,
		server_id BIGINT NOT NULL DEFAULT 1,
		recorded_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		tube_status VARCHAR(50) DEFAULT '',
		accumulated_mas DOUBLE PRECISION DEFAULT 0,
		usage_percentage_tube DOUBLE PRECISION DEFAULT 0,
		anode_temp_celsius DOUBLE PRECISION DEFAULT 0,
		anode_thermal_mhu DOUBLE PRECISION DEFAULT 0,
		cooling_delay_sec INTEGER DEFAULT 0,
		gantry_status VARCHAR(50) DEFAULT '',
		accumulated_revolutions BIGINT DEFAULT 0,
		usage_percentage_gantry DOUBLE PRECISION DEFAULT 0,
		rotation_speed_rpm DOUBLE PRECISION DEFAULT 0,
		emergency_stop_triggered BOOLEAN DEFAULT false
	);
	CREATE INDEX IF NOT EXISTS idx_hw_telemetry_server_date ON hardware_telemetry_snapshots(server_id, recorded_at DESC);

	-- Tabla de auditoría y control de sincronización de archivos de log (evita duplicados y registra fechas)
	CREATE TABLE IF NOT EXISTS log_file_sync_status (
		id BIGSERIAL PRIMARY KEY,
		server_id BIGINT NOT NULL DEFAULT 1,
		filename VARCHAR(255) NOT NULL,
		file_path VARCHAR(500) DEFAULT '',
		file_size VARCHAR(100) DEFAULT '',
		file_mod_time VARCHAR(100) DEFAULT '',
		file_checksum VARCHAR(64) DEFAULT '',
		last_lines_read INTEGER DEFAULT 0,
		total_records_parsed INTEGER DEFAULT 0,
		new_records_inserted INTEGER DEFAULT 0,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_log_file_sync UNIQUE (server_id, filename)
	);
	CREATE INDEX IF NOT EXISTS idx_log_file_sync_server ON log_file_sync_status(server_id);
	`
	if _, err := tx.Exec(query); err != nil {
		return err
	}

	// Migraciones del módulo Field Service Mobile (US-18, US-19, US-20)
	if _, err := tx.Exec(FieldServiceMigrationSQL); err != nil {
		return fmt.Errorf("error en migración Field Service: %w", err)
	}

	return tx.Commit()
}

// seedInitialConfig inserta los valores del archivo .env si la tabla está vacía y asegura la configuración del Resonador.
func (r *DBRepository) seedInitialConfig() error {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM server_configs").Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		initial := &ServerConfig{
			Name:             "Servidor Principal CT99",
			SSHHost:          config.SSHHost,
			SSHPort:          config.SSHPort,
			SSHUser:          config.SSHUser,
			SSHPassword:      config.SSHPassword,
			SSHKeyPath:       config.SSHKeyPath,
			SSHKeyPassphrase: config.SSHKeyPassphrase,
			SSHMode:          config.SSHMode,
			RemoteLogPath:    config.RemoteLogPath,
			ServerPort:       config.ServerPort,
			Modality:         "CT",
			IsActive:         true,
		}
		_, err := r.Create(initial)
		if err != nil {
			return fmt.Errorf("error sembrando valores iniciales: %w", err)
		}
		log.Println("[DB SEED] Configuración inicial de .env guardada exitosamente en PostgreSQL")
	} else {
		// Sincronizar en memoria la configuración activa si ya existía
		active, err := r.GetActive()
		if err == nil && active != nil {
			config.UpdateSSHConfig(active.SSHHost, active.SSHPort, active.SSHUser, active.SSHPassword, active.SSHKeyPath, active.SSHKeyPassphrase, active.RemoteLogPath, active.SSHMode)
		}
	}

	// Verificar si el servidor del Resonador (/home/server/resonador) ya está registrado en BD
	var mriCount int
	err = r.db.QueryRow("SELECT COUNT(*) FROM server_configs WHERE remote_log_path = '/home/server/resonador' OR modality = 'MRI'").Scan(&mriCount)
	if err == nil && mriCount == 0 {
		mriServer := &ServerConfig{
			Name:             "Resonador MRI GE 1.5T LX/Mx",
			SSHHost:          config.SSHHost,
			SSHPort:          config.SSHPort,
			SSHUser:          config.SSHUser,
			SSHPassword:      config.SSHPassword,
			SSHKeyPath:       config.SSHKeyPath,
			SSHKeyPassphrase: config.SSHKeyPassphrase,
			SSHMode:          "legacy",
			RemoteLogPath:    "/home/server/resonador",
			ServerPort:       config.ServerPort,
			Modality:         "MRI",
			IsActive:         false,
		}
		if _, err := r.Create(mriServer); err == nil {
			log.Println("[DB SEED] Configuración de Resonador MRI (/home/server/resonador) sembrada automáticamente")
		}
	}

	return nil
}

// GetAll retorna todas las configuraciones guardadas en PostgreSQL.
func (r *DBRepository) GetAll() ([]ServerConfig, error) {
	rows, err := r.db.Query(`
		SELECT id, name, ssh_host, ssh_port, ssh_user, ssh_password, ssh_key_path, ssh_key_passphrase, ssh_mode, remote_log_path, server_port, modality, is_active, created_at, updated_at
		FROM server_configs
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []ServerConfig
	for rows.Next() {
		var c ServerConfig
		if err := rows.Scan(
			&c.ID, &c.Name, &c.SSHHost, &c.SSHPort, &c.SSHUser, &c.SSHPassword,
			&c.SSHKeyPath, &c.SSHKeyPassphrase, &c.SSHMode, &c.RemoteLogPath, &c.ServerPort,
			&c.Modality, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		configs = append(configs, c)
	}

	if configs == nil {
		configs = []ServerConfig{}
	}
	return configs, nil
}

// GetByID busca una configuración por su identificador único.
func (r *DBRepository) GetByID(id int64) (*ServerConfig, error) {
	var c ServerConfig
	query := `
		SELECT id, name, ssh_host, ssh_port, ssh_user, ssh_password, ssh_key_path, ssh_key_passphrase, ssh_mode, remote_log_path, server_port, modality, is_active, created_at, updated_at
		FROM server_configs
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&c.ID, &c.Name, &c.SSHHost, &c.SSHPort, &c.SSHUser, &c.SSHPassword,
		&c.SSHKeyPath, &c.SSHKeyPassphrase, &c.SSHMode, &c.RemoteLogPath, &c.ServerPort,
		&c.Modality, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("configuración con ID %d no encontrada", id)
		}
		return nil, err
	}
	return &c, nil
}

// GetActive retorna la configuración que se encuentra actualmente activa.
func (r *DBRepository) GetActive() (*ServerConfig, error) {
	var c ServerConfig
	query := `
		SELECT id, name, ssh_host, ssh_port, ssh_user, ssh_password, ssh_key_path, ssh_key_passphrase, ssh_mode, remote_log_path, server_port, modality, is_active, created_at, updated_at
		FROM server_configs
		WHERE is_active = true
		ORDER BY updated_at DESC, id DESC
		LIMIT 1
	`
	err := r.db.QueryRow(query).Scan(
		&c.ID, &c.Name, &c.SSHHost, &c.SSHPort, &c.SSHUser, &c.SSHPassword,
		&c.SSHKeyPath, &c.SSHKeyPassphrase, &c.SSHMode, &c.RemoteLogPath, &c.ServerPort,
		&c.Modality, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

// Create inserta un nuevo registro de configuración en PostgreSQL.
func (r *DBRepository) Create(cfg *ServerConfig) (*ServerConfig, error) {
	if strings.TrimSpace(cfg.SSHHost) == "" {
		return nil, fmt.Errorf("el campo 'ssh_host' es requerido")
	}
	if strings.TrimSpace(cfg.SSHUser) == "" {
		return nil, fmt.Errorf("el campo 'ssh_user' es requerido")
	}
	if cfg.SSHPort <= 0 {
		cfg.SSHPort = 22
	}
	if strings.TrimSpace(cfg.RemoteLogPath) == "" {
		cfg.RemoteLogPath = "/home/server/log"
	}
	if strings.TrimSpace(cfg.ServerPort) == "" {
		cfg.ServerPort = ":8080"
	}
	if strings.TrimSpace(cfg.Name) == "" {
		cfg.Name = fmt.Sprintf("Servidor %s", cfg.SSHHost)
	}
	if strings.TrimSpace(cfg.SSHMode) == "" {
		cfg.SSHMode = "standard"
	}
	if strings.TrimSpace(cfg.Modality) == "" {
		if strings.Contains(strings.ToLower(cfg.RemoteLogPath), "resonador") || strings.Contains(strings.ToLower(cfg.Name), "resonador") || strings.Contains(strings.ToLower(cfg.Name), "mri") {
			cfg.Modality = "MRI"
		} else {
			cfg.Modality = "CT"
		}
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if cfg.IsActive {
		if _, err := tx.Exec("UPDATE server_configs SET is_active = false"); err != nil {
			return nil, err
		}
	}

	query := `
		INSERT INTO server_configs (name, ssh_host, ssh_port, ssh_user, ssh_password, ssh_key_path, ssh_key_passphrase, ssh_mode, remote_log_path, server_port, modality, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRow(
		query,
		cfg.Name, cfg.SSHHost, cfg.SSHPort, cfg.SSHUser, cfg.SSHPassword,
		cfg.SSHKeyPath, cfg.SSHKeyPassphrase, cfg.SSHMode, cfg.RemoteLogPath, cfg.ServerPort, cfg.Modality, cfg.IsActive,
	).Scan(&cfg.ID, &cfg.CreatedAt, &cfg.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	if cfg.IsActive {
		config.UpdateSSHConfig(cfg.SSHHost, cfg.SSHPort, cfg.SSHUser, cfg.SSHPassword, cfg.SSHKeyPath, cfg.SSHKeyPassphrase, cfg.RemoteLogPath, cfg.SSHMode)
	}

	return cfg, nil
}

// Update modifica una configuración existente por su ID.
func (r *DBRepository) Update(id int64, cfg *ServerConfig) (*ServerConfig, error) {
	existing, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(cfg.Name) != "" {
		existing.Name = cfg.Name
	}
	if strings.TrimSpace(cfg.SSHHost) != "" {
		existing.SSHHost = cfg.SSHHost
	}
	if cfg.SSHPort > 0 {
		existing.SSHPort = cfg.SSHPort
	}
	if strings.TrimSpace(cfg.SSHUser) != "" {
		existing.SSHUser = cfg.SSHUser
	}
	// Password y llaves se actualizan si se especifican
	existing.SSHPassword = cfg.SSHPassword
	existing.SSHKeyPath = cfg.SSHKeyPath
	existing.SSHKeyPassphrase = cfg.SSHKeyPassphrase

	if strings.TrimSpace(cfg.SSHMode) != "" {
		existing.SSHMode = cfg.SSHMode
	}
	if strings.TrimSpace(cfg.Modality) != "" {
		existing.Modality = cfg.Modality
	}
	if strings.TrimSpace(cfg.RemoteLogPath) != "" {
		existing.RemoteLogPath = cfg.RemoteLogPath
	}
	if strings.TrimSpace(cfg.ServerPort) != "" {
		existing.ServerPort = cfg.ServerPort
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if cfg.IsActive {
		if _, err := tx.Exec("UPDATE server_configs SET is_active = false"); err != nil {
			return nil, err
		}
		existing.IsActive = true
	}

	query := `
		UPDATE server_configs
		SET name = $1, ssh_host = $2, ssh_port = $3, ssh_user = $4, ssh_password = $5,
		    ssh_key_path = $6, ssh_key_passphrase = $7, ssh_mode = $8, remote_log_path = $9,
		    server_port = $10, modality = $11, is_active = $12, updated_at = CURRENT_TIMESTAMP
		WHERE id = $13
		RETURNING updated_at
	`
	err = tx.QueryRow(
		query,
		existing.Name, existing.SSHHost, existing.SSHPort, existing.SSHUser,
		existing.SSHPassword, existing.SSHKeyPath, existing.SSHKeyPassphrase,
		existing.SSHMode, existing.RemoteLogPath, existing.ServerPort, existing.Modality, existing.IsActive, id,
	).Scan(&existing.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	if existing.IsActive {
		config.UpdateSSHConfig(existing.SSHHost, existing.SSHPort, existing.SSHUser, existing.SSHPassword, existing.SSHKeyPath, existing.SSHKeyPassphrase, existing.RemoteLogPath, existing.SSHMode)
	}

	return existing, nil
}

// Delete elimina una configuración por ID.
func (r *DBRepository) Delete(id int64) error {
	existing, err := r.GetByID(id)
	if err != nil {
		return err
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM server_configs").Scan(&total); err == nil && total <= 1 {
		return fmt.Errorf("no es posible eliminar la única configuración disponible en la base de datos")
	}

	query := "DELETE FROM server_configs WHERE id = $1"
	_, err = r.db.Exec(query, id)
	if err != nil {
		return err
	}

	// Si se eliminó la activa, marcar la primera disponible como activa
	if existing.IsActive {
		var nextID int64
		if err := r.db.QueryRow("SELECT id FROM server_configs ORDER BY id ASC LIMIT 1").Scan(&nextID); err == nil {
			r.SetActive(nextID)
		}
	}

	return nil
}

// SetActive establece una configuración como activa y actualiza las credenciales SSH en caliente.
func (r *DBRepository) SetActive(id int64) (*ServerConfig, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("UPDATE server_configs SET is_active = false"); err != nil {
		return nil, err
	}

	res, err := tx.Exec("UPDATE server_configs SET is_active = true, updated_at = CURRENT_TIMESTAMP WHERE id = $1", id)
	if err != nil {
		return nil, err
	}

	rowsAff, _ := res.RowsAffected()
	if rowsAff == 0 {
		return nil, fmt.Errorf("configuración con ID %d no existe", id)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	active, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	config.UpdateSSHConfig(active.SSHHost, active.SSHPort, active.SSHUser, active.SSHPassword, active.SSHKeyPath, active.SSHKeyPassphrase, active.RemoteLogPath, active.SSHMode)

	return active, nil
}
