package database

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"time"

	"mitfv2/internal/parser"
	"mitfv2/services"
)

// LogStorageRepository define las operaciones para persistir datos parseados en PostgreSQL.
type LogStorageRepository struct {
	db *sql.DB
}

// LogFileSyncStatus modela el registro de auditoría de sincronización de cada archivo de log.
type LogFileSyncStatus struct {
	ID                 int64     `json:"id"`
	ServerID           int64     `json:"server_id"`
	Filename           string    `json:"filename"`
	FilePath           string    `json:"file_path"`
	FileSize           string    `json:"file_size"`
	FileModTime        string    `json:"file_mod_time"`
	FileChecksum       string    `json:"file_checksum"`
	LastLinesRead      int       `json:"last_lines_read"`
	TotalRecordsParsed int       `json:"total_records_parsed"`
	NewRecordsInserted int       `json:"new_records_inserted"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// HardwareTelemetrySnapshot modela una instantánea histórica de telemetría guardada en PostgreSQL.
type HardwareTelemetrySnapshot struct {
	ID                     int64     `json:"id"`
	ServerID               int64     `json:"server_id"`
	RecordedAt             time.Time `json:"recorded_at"`
	TubeStatus             string    `json:"tube_status"`
	AccumulatedMas         float64   `json:"accumulated_mas"`
	UsagePercentageTube    float64   `json:"usage_percentage_tube"`
	AnodeTempCelsius       float64   `json:"anode_temp_celsius"`
	AnodeThermalMHU        float64   `json:"anode_thermal_mhu"`
	CoolingDelaySec        int       `json:"cooling_delay_sec"`
	GantryStatus           string    `json:"gantry_status"`
	AccumulatedRevolutions int64     `json:"accumulated_revolutions"`
	UsagePercentageGantry  float64   `json:"usage_percentage_gantry"`
	RotationSpeedRPM       float64   `json:"rotation_speed_rpm"`
	EmergencyStopTriggered bool      `json:"emergency_stop_triggered"`
}

// NewLogStorageRepository crea una nueva instancia para almacenar logs y telemetría parseada.
func NewLogStorageRepository(db *sql.DB) *LogStorageRepository {
	return &LogStorageRepository{db: db}
}

// ComputeChecksum genera un hash SHA-256 sobre el contenido de texto para detectar si cambió.
func ComputeChecksum(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}

// GetLogFileSyncStatus consulta el estado de sincronización previo de un archivo de log específico.
func (s *LogStorageRepository) GetLogFileSyncStatus(serverID int64, filename string) (*LogFileSyncStatus, error) {
	if s.db == nil {
		return nil, nil
	}

	query := `
		SELECT id, server_id, filename, file_path, file_size, file_mod_time,
		       file_checksum, last_lines_read, total_records_parsed, new_records_inserted,
		       created_at, updated_at
		FROM log_file_sync_status
		WHERE server_id = $1 AND filename = $2
	`
	var st LogFileSyncStatus
	err := s.db.QueryRow(query, serverID, filename).Scan(
		&st.ID, &st.ServerID, &st.Filename, &st.FilePath, &st.FileSize, &st.FileModTime,
		&st.FileChecksum, &st.LastLinesRead, &st.TotalRecordsParsed, &st.NewRecordsInserted,
		&st.CreatedAt, &st.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &st, nil
}

// GetAllLogFileSyncStatus lista el estado de sincronización de todos los archivos procesados.
func (s *LogStorageRepository) GetAllLogFileSyncStatus(serverID int64) ([]LogFileSyncStatus, error) {
	if s.db == nil {
		return []LogFileSyncStatus{}, nil
	}

	query := `
		SELECT id, server_id, filename, file_path, file_size, file_mod_time,
		       file_checksum, last_lines_read, total_records_parsed, new_records_inserted,
		       created_at, updated_at
		FROM log_file_sync_status
		WHERE ($1 <= 0 OR server_id = $1)
		ORDER BY updated_at DESC
	`
	rows, err := s.db.Query(query, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []LogFileSyncStatus
	for rows.Next() {
		var st LogFileSyncStatus
		if err := rows.Scan(
			&st.ID, &st.ServerID, &st.Filename, &st.FilePath, &st.FileSize, &st.FileModTime,
			&st.FileChecksum, &st.LastLinesRead, &st.TotalRecordsParsed, &st.NewRecordsInserted,
			&st.CreatedAt, &st.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, st)
	}
	if list == nil {
		list = []LogFileSyncStatus{}
	}
	return list, nil
}

// RecordFileSyncStatus registra o actualiza la fecha de sincronización (created_at y updated_at) y métricas.
func (s *LogStorageRepository) RecordFileSyncStatus(serverID int64, filename, filePath, fileSize, fileModTime, checksum string, linesRead, parsedCount, insertedCount int) error {
	if s.db == nil {
		return nil
	}

	query := `
		INSERT INTO log_file_sync_status (
			server_id, filename, file_path, file_size, file_mod_time,
			file_checksum, last_lines_read, total_records_parsed, new_records_inserted,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (server_id, filename) DO UPDATE SET
			file_path = EXCLUDED.file_path,
			file_size = EXCLUDED.file_size,
			file_mod_time = EXCLUDED.file_mod_time,
			file_checksum = EXCLUDED.file_checksum,
			last_lines_read = EXCLUDED.last_lines_read,
			total_records_parsed = EXCLUDED.total_records_parsed,
			new_records_inserted = log_file_sync_status.new_records_inserted + EXCLUDED.new_records_inserted,
			updated_at = CURRENT_TIMESTAMP
	`
	_, err := s.db.Exec(query, serverID, filename, filePath, fileSize, fileModTime, checksum, linesRead, parsedCount, insertedCount)
	return err
}

// SaveParsedLogs guarda en batch registros de gesys_ct99.log evitando duplicados por (server_id, sr_id, epoch).
// Retorna cuántos registros nuevos fueron efectivamente insertados.
func (s *LogStorageRepository) SaveParsedLogs(serverID int64, records []parser.GELogRecord) (int, error) {
	if len(records) == 0 || s.db == nil {
		return 0, nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO parsed_logs (
			server_id, sr_id, log_date, log_timestamp, epoch, ermes_code,
			severity_code, severity, host, process, source_file, device,
			serial_number, tube_health_index, tube_heat_load, accumulated_scans,
			total_slice_count, mas_accumulated, gantry_revolutions, tube_temperature,
			message, source_filename, file_sha256, line_start, line_end, byte_offset,
			event_seq, exception_class, original_severity, alarm_category, exam_series_scan, channel
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32)
		ON CONFLICT (server_id, sr_id, epoch) DO UPDATE SET
			message = EXCLUDED.message,
			severity = EXCLUDED.severity,
			severity_code = EXCLUDED.severity_code,
			ermes_code = EXCLUDED.ermes_code,
			tube_temperature = EXCLUDED.tube_temperature,
			mas_accumulated = EXCLUDED.mas_accumulated,
			gantry_revolutions = EXCLUDED.gantry_revolutions,
			source_filename = EXCLUDED.source_filename,
			file_sha256 = EXCLUDED.file_sha256,
			line_start = EXCLUDED.line_start,
			line_end = EXCLUDED.line_end,
			byte_offset = EXCLUDED.byte_offset,
			event_seq = EXCLUDED.event_seq,
			exception_class = EXCLUDED.exception_class,
			original_severity = EXCLUDED.original_severity,
			alarm_category = EXCLUDED.alarm_category,
			exam_series_scan = EXCLUDED.exam_series_scan,
			channel = EXCLUDED.channel
	`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	inserted := 0
	for _, r := range records {
		srID := strings.TrimSpace(r.SRID)
		if srID == "" {
			continue
		}

		var parsedTime *time.Time
		if r.Timestamp != "" {
			if t, err := time.Parse("2006-01-02 15:04:05", r.Timestamp); err == nil {
				parsedTime = &t
			}
		}

		res, err := stmt.Exec(
			serverID,
			srID,
			r.Date,
			parsedTime,
			r.Epoch,
			r.ErmesCode,
			r.SeverityCode,
			r.Severity,
			r.Host,
			r.Process,
			r.SourceFile,
			r.Device,
			r.SerialNumber,
			r.TubeHealthIndex,
			r.TubeHeatLoad,
			r.AccumulatedScans,
			r.TotalSliceCount,
			r.MasAccumulated,
			r.GantryRevolutions,
			r.TubeTemperature,
			r.Message,
			r.SourceFilename,
			r.FileSHA256,
			r.LineStart,
			r.LineEnd,
			r.ByteOffset,
			r.EventSeq,
			r.ExceptionClass,
			r.OriginalSeverity,
			r.AlarmCategory,
			r.ExamSeriesScan,
			r.Channel,
		)
		if err == nil {
			if aff, _ := res.RowsAffected(); aff > 0 {
				inserted++
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return inserted, nil
}

// SaveTubeWarmupCycles guarda ciclos de calentamiento de tubo en PostgreSQL evitando duplicados.
func (s *LogStorageRepository) SaveTubeWarmupCycles(serverID int64, cycles []services.WarmupRoutineCycle) (int, error) {
	if len(cycles) == 0 || s.db == nil {
		return 0, nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO parsed_tube_warmup (
			server_id, routine_type, status, start_time, start_epoch,
			end_time, end_epoch, duration_seconds, initial_temp_celsius,
			final_temp_celsius, temp_rise_celsius, process, start_ermes_code,
			end_ermes_code, start_sr_id, end_sr_id, details
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		ON CONFLICT (server_id, routine_type, start_epoch) DO UPDATE SET
			status = EXCLUDED.status,
			final_temp_celsius = EXCLUDED.final_temp_celsius,
			temp_rise_celsius = EXCLUDED.temp_rise_celsius,
			duration_seconds = EXCLUDED.duration_seconds,
			end_epoch = EXCLUDED.end_epoch,
			end_time = EXCLUDED.end_time,
			details = EXCLUDED.details
	`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	count := 0
	for _, c := range cycles {
		var startTime *time.Time
		if c.StartTimeISO != "" {
			if t, err := time.Parse(time.RFC3339, c.StartTimeISO); err == nil {
				startTime = &t
			}
		}
		var endTime *time.Time
		if c.EndTimeISO != "" {
			if t, err := time.Parse(time.RFC3339, c.EndTimeISO); err == nil {
				endTime = &t
			}
		}

		res, err := stmt.Exec(
			serverID,
			c.RoutineType,
			c.Status,
			startTime,
			c.StartEpoch,
			endTime,
			c.EndEpoch,
			c.DurationSeconds,
			c.InitialTempCelsius,
			c.FinalTempCelsius,
			c.TempRiseCelsius,
			c.Process,
			c.StartErmesCode,
			c.EndErmesCode,
			c.StartSRID,
			c.EndSRID,
			c.Details,
		)
		if err == nil {
			if aff, _ := res.RowsAffected(); aff > 0 {
				count++
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return count, nil
}

// SaveCANFrames guarda tramas de bus CAN de jedi_can_at_error.log en PostgreSQL evitando duplicados.
func (s *LogStorageRepository) SaveCANFrames(serverID int64, frames []parser.CANFrame) (int, error) {
	if len(frames) == 0 || s.db == nil {
		return 0, nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO parsed_can_frames (
			server_id, timestamp_ms, direction, can_id, dlc, payload, is_heartbeat, subsystem_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (server_id, timestamp_ms, can_id, direction) DO NOTHING
	`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	count := 0
	for _, f := range frames {
		payloadStr := strings.Join(f.Payload, " ")
		res, err := stmt.Exec(
			serverID,
			f.TimestampMS,
			f.Direction,
			f.CANID,
			f.DLC,
			payloadStr,
			f.IsHeartbeat,
			f.SubsystemID,
		)
		if err == nil {
			if aff, _ := res.RowsAffected(); aff > 0 {
				count++
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return count, nil
}

// SaveHardwareTelemetrySnapshot guarda una instantánea histórica de telemetría del tubo y gantry.
func (s *LogStorageRepository) SaveHardwareTelemetrySnapshot(serverID int64, tube services.TubeHealthData, gantry services.GantryStatsData) error {
	if s.db == nil {
		return nil
	}

	query := `
		INSERT INTO hardware_telemetry_snapshots (
			server_id, tube_status, accumulated_mas, usage_percentage_tube,
			anode_temp_celsius, anode_thermal_mhu,
			gantry_status, accumulated_revolutions, usage_percentage_gantry
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := s.db.Exec(
		query,
		serverID,
		tube.Status,
		tube.AccumulatedMas,
		tube.UsagePercentage,
		tube.AnodeTemperatureCelsius,
		tube.AnodeThermalCapacityMHU,
		gantry.Status,
		gantry.AccumulatedRevolutions,
		gantry.UsagePercentage,
	)
	return err
}

// GetHardwareTelemetrySnapshots recupera el historial de instantáneas de telemetría guardadas en PostgreSQL.
func (s *LogStorageRepository) GetHardwareTelemetrySnapshots(serverID int64, limit int) ([]HardwareTelemetrySnapshot, error) {
	if s.db == nil {
		return []HardwareTelemetrySnapshot{}, nil
	}

	if limit <= 0 || limit > 500 {
		limit = 100
	}

	query := `
		SELECT id, server_id, recorded_at, tube_status, accumulated_mas, usage_percentage_tube,
		       anode_temp_celsius, anode_thermal_mhu, cooling_delay_sec, gantry_status,
		       accumulated_revolutions, usage_percentage_gantry, rotation_speed_rpm,
		       emergency_stop_triggered
		FROM hardware_telemetry_snapshots
		WHERE ($1 <= 0 OR server_id = $1)
		ORDER BY recorded_at DESC
		LIMIT $2
	`
	rows, err := s.db.Query(query, serverID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []HardwareTelemetrySnapshot
	for rows.Next() {
		var sn HardwareTelemetrySnapshot
		if err := rows.Scan(
			&sn.ID,
			&sn.ServerID,
			&sn.RecordedAt,
			&sn.TubeStatus,
			&sn.AccumulatedMas,
			&sn.UsagePercentageTube,
			&sn.AnodeTempCelsius,
			&sn.AnodeThermalMHU,
			&sn.CoolingDelaySec,
			&sn.GantryStatus,
			&sn.AccumulatedRevolutions,
			&sn.UsagePercentageGantry,
			&sn.RotationSpeedRPM,
			&sn.EmergencyStopTriggered,
		); err != nil {
			return nil, err
		}
		list = append(list, sn)
	}
	if list == nil {
		list = []HardwareTelemetrySnapshot{}
	}
	return list, nil
}
