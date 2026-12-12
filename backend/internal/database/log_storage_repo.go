package database

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"mitfv2/internal/parser"
	"mitfv2/services"
)

// Constantes de tamaño de lote para batch upserts en PostgreSQL (límite PG: 65,535 parámetros por query).
const (
	ParsedLogsBatchSize  = 500 // 500 * 32 cols = 16,000 params
	WarmupBatchSize      = 500 // 500 * 17 cols = 8,500 params
	CANFramesBatchSize   = 1000 // 1000 * 8 cols = 8,000 params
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

// BuildParsedLogsBatchQuery construye una sentencia INSERT multi-fila (US-16) deduplicando
// claves (sr_id, epoch) dentro del mismo lote para evitar errores ON CONFLICT DO UPDATE en PostgreSQL.
func BuildParsedLogsBatchQuery(serverID int64, batch []parser.GELogRecord) (string, []interface{}, int) {
	const numCols = 32
	if len(batch) == 0 {
		return "", nil, 0
	}

	// Deduplicar por (sr_id, epoch) dentro del mismo lote conservando la última ocurrencia
	type dedupKey struct {
		srID  string
		epoch int64
	}
	lastIndex := make(map[dedupKey]int, len(batch))
	for i := range batch {
		srID := strings.TrimSpace(batch[i].SRID)
		if srID == "" {
			continue
		}
		lastIndex[dedupKey{srID: srID, epoch: batch[i].Epoch}] = i
	}

	effective := make([]parser.GELogRecord, 0, len(lastIndex))
	for i := range batch {
		srID := strings.TrimSpace(batch[i].SRID)
		if srID == "" {
			continue
		}
		if lastIndex[dedupKey{srID: srID, epoch: batch[i].Epoch}] == i {
			effective = append(effective, batch[i])
		}
	}
	if len(effective) == 0 {
		return "", nil, 0
	}

	var sb strings.Builder
	sb.Grow(len(effective)*140 + 600)
	sb.WriteString(`INSERT INTO parsed_logs (
		server_id, sr_id, log_date, log_timestamp, epoch, ermes_code,
		severity_code, severity, host, process, source_file, device,
		serial_number, tube_health_index, tube_heat_load, accumulated_scans,
		total_slice_count, mas_accumulated, gantry_revolutions, tube_temperature,
		message, source_filename, file_sha256, line_start, line_end, byte_offset,
		event_seq, exception_class, original_severity, alarm_category, exam_series_scan, channel
	) VALUES `)

	args := make([]interface{}, 0, len(effective)*numCols)
	paramIdx := 1

	for rowIdx, r := range effective {
		if rowIdx > 0 {
			sb.WriteByte(',')
		}
		sb.WriteByte('(')
		for col := 0; col < numCols; col++ {
			if col > 0 {
				sb.WriteByte(',')
			}
			sb.WriteByte('$')
			sb.WriteString(strconv.Itoa(paramIdx))
			paramIdx++
		}
		sb.WriteByte(')')

		var parsedTime *time.Time
		if r.Timestamp != "" {
			if t, err := time.Parse("2006-01-02 15:04:05", r.Timestamp); err == nil {
				parsedTime = &t
			}
		}

		args = append(args,
			serverID,
			strings.TrimSpace(r.SRID),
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
	}

	sb.WriteString(` ON CONFLICT (server_id, sr_id, epoch) DO UPDATE SET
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
		channel = EXCLUDED.channel`)

	return sb.String(), args, len(effective)
}

// SaveParsedLogs guarda en lotes multi-fila (batch upsert US-16) registros de gesys_ct99.log
// evitando duplicados por (server_id, sr_id, epoch). Reduce ~23k round-trips a ~46 lotes.
func (s *LogStorageRepository) SaveParsedLogs(serverID int64, records []parser.GELogRecord) (int, error) {
	if len(records) == 0 || s.db == nil {
		return 0, nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	inserted := 0
	for start := 0; start < len(records); start += ParsedLogsBatchSize {
		end := start + ParsedLogsBatchSize
		if end > len(records) {
			end = len(records)
		}
		query, args, rowCount := BuildParsedLogsBatchQuery(serverID, records[start:end])
		if rowCount == 0 {
			continue
		}
		res, err := tx.Exec(query, args...)
		if err != nil {
			return inserted, fmt.Errorf("error en batch upsert parsed_logs [%d:%d]: %w", start, end, err)
		}
		if aff, err := res.RowsAffected(); err == nil {
			inserted += int(aff)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return inserted, nil
}

// SaveParsedLogsIfChanged verifica primero en log_file_sync_status si el checksum SHA-256 y el conteo
// ya coinciden para omitir re-escrituras redundantes (US-16). Retorna (inserted, skipped, error).
func (s *LogStorageRepository) SaveParsedLogsIfChanged(
	serverID int64,
	filename string,
	fileSize string,
	checksum string,
	linesRead int,
	records []parser.GELogRecord,
) (int, bool, error) {
	if s.db == nil || len(records) == 0 {
		return 0, true, nil
	}

	if checksum != "" && filename != "" {
		if prev, err := s.GetLogFileSyncStatus(serverID, filename); err == nil && prev != nil {
			if prev.FileChecksum == checksum && prev.TotalRecordsParsed == len(records) {
				return 0, true, nil
			}
		}
	}

	inserted, err := s.SaveParsedLogs(serverID, records)
	if err != nil {
		return inserted, false, err
	}
	_ = s.RecordFileSyncStatus(serverID, filename, "", fileSize, "", checksum, linesRead, len(records), inserted)
	return inserted, false, nil
}

// QueryParsedLogs consulta registros persistidos en PostgreSQL usando los índices compuestos (US-16).
func (s *LogStorageRepository) QueryParsedLogs(serverID int64, opts parser.FilterOptions) ([]parser.GELogRecord, int, error) {
	if s.db == nil {
		return []parser.GELogRecord{}, 0, nil
	}

	where := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1

	if serverID > 0 {
		where = append(where, fmt.Sprintf("server_id = $%d", argIdx))
		args = append(args, serverID)
		argIdx++
	}
	if opts.AlarmCategory != "" {
		cat := strings.ToUpper(strings.TrimSpace(opts.AlarmCategory))
		if cat == "ALARMS" || cat == "ALL_ALARMS" {
			where = append(where, "alarm_category <> 'INFO'")
		} else {
			where = append(where, fmt.Sprintf("alarm_category = $%d", argIdx))
			args = append(args, cat)
			argIdx++
		}
	}
	if opts.ErmesCode != "" {
		where = append(where, fmt.Sprintf("ermes_code = $%d", argIdx))
		args = append(args, strings.TrimSpace(opts.ErmesCode))
		argIdx++
	}
	if opts.Exam != "" {
		where = append(where, fmt.Sprintf("exam_series_scan ILIKE $%d", argIdx))
		args = append(args, "%"+strings.TrimSpace(opts.Exam)+"%")
		argIdx++
	}
	if opts.Host != "" {
		where = append(where, fmt.Sprintf("(host ILIKE $%d OR process ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+strings.TrimSpace(opts.Host)+"%")
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")

	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM parsed_logs WHERE "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := opts.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	page := opts.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	query := fmt.Sprintf(`
		SELECT sr_id, log_date, epoch, ermes_code, severity_code, severity,
		       host, process, source_file, device, message,
		       source_filename, file_sha256, line_start, line_end, byte_offset,
		       event_seq, exception_class, original_severity, alarm_category, exam_series_scan, channel
		FROM parsed_logs
		WHERE %s
		ORDER BY epoch DESC, event_seq DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]parser.GELogRecord, 0, limit)
	for rows.Next() {
		var r parser.GELogRecord
		if err := rows.Scan(
			&r.SRID, &r.Date, &r.Epoch, &r.ErmesCode, &r.SeverityCode, &r.Severity,
			&r.Host, &r.Process, &r.SourceFile, &r.Device, &r.Message,
			&r.SourceFilename, &r.FileSHA256, &r.LineStart, &r.LineEnd, &r.ByteOffset,
			&r.EventSeq, &r.ExceptionClass, &r.OriginalSeverity, &r.AlarmCategory, &r.ExamSeriesScan, &r.Channel,
		); err != nil {
			return nil, 0, err
		}
		if r.Epoch > 0 {
			t := time.Unix(r.Epoch, 0).UTC()
			r.Timestamp = t.Format("2006-01-02 15:04:05")
			r.TimestampISO = t.Format(time.RFC3339)
		}
		r.AlarmCategoryLbl = parser.AlarmCategoryLabel(r.AlarmCategory)
		r.IsAlarm = r.AlarmCategory != parser.AlarmCategoryInfo
		out = append(out, r)
	}
	return out, total, nil
}

// SaveTubeWarmupCycles guarda ciclos de calentamiento de tubo en PostgreSQL en lotes multi-fila (US-16).
func (s *LogStorageRepository) SaveTubeWarmupCycles(serverID int64, cycles []services.WarmupRoutineCycle) (int, error) {
	if len(cycles) == 0 || s.db == nil {
		return 0, nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	const numCols = 17
	count := 0
	for start := 0; start < len(cycles); start += WarmupBatchSize {
		end := start + WarmupBatchSize
		if end > len(cycles) {
			end = len(cycles)
		}
		chunk := cycles[start:end]

		type wKey struct {
			routineType string
			startEpoch  int64
		}
		lastIdx := make(map[wKey]int, len(chunk))
		for i, c := range chunk {
			lastIdx[wKey{c.RoutineType, c.StartEpoch}] = i
		}
		var effective []services.WarmupRoutineCycle
		for i, c := range chunk {
			if lastIdx[wKey{c.RoutineType, c.StartEpoch}] == i {
				effective = append(effective, c)
			}
		}
		if len(effective) == 0 {
			continue
		}

		var sb strings.Builder
		sb.WriteString(`INSERT INTO parsed_tube_warmup (
			server_id, routine_type, status, start_time, start_epoch,
			end_time, end_epoch, duration_seconds, initial_temp_celsius,
			final_temp_celsius, temp_rise_celsius, process, start_ermes_code,
			end_ermes_code, start_sr_id, end_sr_id, details
		) VALUES `)
		args := make([]interface{}, 0, len(effective)*numCols)
		p := 1
		for idx, c := range effective {
			if idx > 0 {
				sb.WriteByte(',')
			}
			sb.WriteByte('(')
			for col := 0; col < numCols; col++ {
				if col > 0 {
					sb.WriteByte(',')
				}
				sb.WriteByte('$')
				sb.WriteString(strconv.Itoa(p))
				p++
			}
			sb.WriteByte(')')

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
			args = append(args,
				serverID, c.RoutineType, c.Status, startTime, c.StartEpoch,
				endTime, c.EndEpoch, c.DurationSeconds, c.InitialTempCelsius,
				c.FinalTempCelsius, c.TempRiseCelsius, c.Process, c.StartErmesCode,
				c.EndErmesCode, c.StartSRID, c.EndSRID, c.Details,
			)
		}
		sb.WriteString(` ON CONFLICT (server_id, routine_type, start_epoch) DO UPDATE SET
			status = EXCLUDED.status,
			final_temp_celsius = EXCLUDED.final_temp_celsius,
			temp_rise_celsius = EXCLUDED.temp_rise_celsius,
			duration_seconds = EXCLUDED.duration_seconds,
			end_epoch = EXCLUDED.end_epoch,
			end_time = EXCLUDED.end_time,
			details = EXCLUDED.details`)

		res, err := tx.Exec(sb.String(), args...)
		if err != nil {
			return count, err
		}
		if aff, err := res.RowsAffected(); err == nil {
			count += int(aff)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return count, nil
}

// SaveCANFrames guarda tramas de bus CAN de jedi_can_at_error.log en PostgreSQL en lotes multi-fila (US-16).
func (s *LogStorageRepository) SaveCANFrames(serverID int64, frames []parser.CANFrame) (int, error) {
	if len(frames) == 0 || s.db == nil {
		return 0, nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	const numCols = 8
	count := 0
	for start := 0; start < len(frames); start += CANFramesBatchSize {
		end := start + CANFramesBatchSize
		if end > len(frames) {
			end = len(frames)
		}
		chunk := frames[start:end]

		var sb strings.Builder
		sb.WriteString(`INSERT INTO parsed_can_frames (
			server_id, timestamp_ms, direction, can_id, dlc, payload, is_heartbeat, subsystem_id
		) VALUES `)
		args := make([]interface{}, 0, len(chunk)*numCols)
		p := 1
		for idx, f := range chunk {
			if idx > 0 {
				sb.WriteByte(',')
			}
			sb.WriteByte('(')
			for col := 0; col < numCols; col++ {
				if col > 0 {
					sb.WriteByte(',')
				}
				sb.WriteByte('$')
				sb.WriteString(strconv.Itoa(p))
				p++
			}
			sb.WriteByte(')')
			args = append(args,
				serverID, f.TimestampMS, f.Direction, f.CANID,
				f.DLC, strings.Join(f.Payload, " "), f.IsHeartbeat, f.SubsystemID,
			)
		}
		sb.WriteString(` ON CONFLICT (server_id, timestamp_ms, can_id, direction) DO NOTHING`)

		res, err := tx.Exec(sb.String(), args...)
		if err != nil {
			return count, err
		}
		if aff, err := res.RowsAffected(); err == nil {
			count += int(aff)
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
