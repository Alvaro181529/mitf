package database

import (
	"database/sql"
	"strings"
	"time"

	"mitfv2/internal/parser"
	"mitfv2/services"
)

// LogStorageRepository define las operaciones para persistir datos parseados en PostgreSQL.
type LogStorageRepository struct {
	db *sql.DB
}

// NewLogStorageRepository crea una nueva instancia para almacenar logs y telemetría parseada.
func NewLogStorageRepository(db *sql.DB) *LogStorageRepository {
	return &LogStorageRepository{db: db}
}

// SaveParsedLogs guarda en batch registros de gesys_ct99.log evitando duplicados por (server_id, sr_id, epoch).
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
			message
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		ON CONFLICT (server_id, sr_id, epoch) DO UPDATE SET
			message = EXCLUDED.message,
			severity = EXCLUDED.severity,
			severity_code = EXCLUDED.severity_code,
			ermes_code = EXCLUDED.ermes_code,
			tube_temperature = EXCLUDED.tube_temperature,
			mas_accumulated = EXCLUDED.mas_accumulated,
			gantry_revolutions = EXCLUDED.gantry_revolutions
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

		_, err := stmt.Exec(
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
		)
		if err == nil {
			inserted++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return inserted, nil
}

// SaveTubeWarmupCycles guarda ciclos de calentamiento de tubo en PostgreSQL.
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

		_, err := stmt.Exec(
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
			count++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return count, nil
}

// SaveCANFrames guarda tramas de bus CAN de jedi_can_at_error.log en PostgreSQL.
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
		_, err := stmt.Exec(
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
			count++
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
