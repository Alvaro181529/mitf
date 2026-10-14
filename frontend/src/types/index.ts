// Tipos y Modelos TypeScript alineados con el Backend en Go (MITFV2)

export interface ServerInfo {
  host: string
  port: number
  user: string
  id?: number
  name?: string
  is_active?: boolean
  ssh_mode?: "standard" | "legacy" | string
}

export interface TubeHealthData {
  accumulated_mas: number
  limit_nominal_mas: number
  usage_percentage: number
  anode_temperature_celsius: number
  anode_thermal_capacity_mhu: number
  status: "NORMAL" | "WARNING" | "CRITICAL" | string
}

export interface GantryStatsData {
  accumulated_revolutions: number
  limit_revolutions: number
  usage_percentage: number
  status: "OPERATIONAL" | "WARNING" | "CRITICAL" | string
}

export interface TSMSubsystemHealth {
  id: number
  name: string
  associated_processes?: string[]
  status: "NORMAL" | "WARNING" | "CRITICAL" | "OK" | string
  active_warnings?: number
  active_alerts_count?: number
  last_alert_message?: string
}

export interface HardwareSummaryData {
  tube_rx: TubeHealthData
  gantry_rotor: GantryStatsData
  subsystems?: TSMSubsystemHealth[]
  tsm_subsystems_health?: TSMSubsystemHealth[]
  active_warnings_count?: number
}

// -------------------------------------------------------------
// Rutinas de Calentamiento de Tubo (Warm-up Routines)
// -------------------------------------------------------------
export interface WarmupRoutineCycle {
  id: number
  routine_type: "COLD_TUBE_WARMUP" | "WARMUP_II" | "FAST_CALIBRATION" | "SKIPPED_WARMUP" | string
  status: "COMPLETED" | "INCOMPLETE" | string
  start_time: string
  start_time_iso?: string
  start_epoch?: number
  end_time?: string
  end_time_iso?: string
  end_epoch?: number
  duration_seconds: number
  initial_temp_celsius: number
  final_temp_celsius: number
  temp_rise_celsius: number
  process: string
  start_ermes_code: string
  end_ermes_code: string
  start_sr_id: string
  end_sr_id: string
  details?: string
}

export interface SkippedWarmupEvent {
  sr_id: string
  date: string
  timestamp_iso?: string
  epoch?: number
  exam_id: string
  max_ma_120kv: number
  max_ma_140kv: number
  severity: string
  ermes_code: string
  process: string
  message: string
}

export interface WarmupSummary {
  total_completed_routines: number
  total_skipped_events: number
  last_routine_date?: string
  last_routine_date_iso?: string
  last_initial_temp_celsius: number
  last_final_temp_celsius: number
  last_temp_rise_celsius: number
  average_temp_rise_celsius: number
  average_duration_seconds: number
  tube_thermal_status: "READY" | "NEEDS_WARMUP" | "OVERHEATED" | string
  compliance_status: "COMPLIANT" | "ATTENTION_REQUIRED" | string
  latest_skipped_event?: SkippedWarmupEvent
}

export interface TubeWarmupResponse {
  status: string
  timestamp: string
  server_info?: ServerInfo
  summary: WarmupSummary
  routines: WarmupRoutineCycle[]
  skipped_events: SkippedWarmupEvent[]
}

// -------------------------------------------------------------
// Bus CAN (jedi_can_at_error.log)
// -------------------------------------------------------------
export interface CANFrame {
  timestamp_ms: number
  direction: "T" | "R" | string
  can_id: string
  dlc: number
  payload: string[]
  is_heartbeat: boolean
  subsystem_id: number
}

export interface JediCanLogsResponse {
  status: string
  timestamp: string
  server_info?: ServerInfo
  file: string
  lines: number
  subsystem_id: number
  subsystem_name: string
  total_frames: number
  frames: CANFrame[]
  content: string
}

export interface InteractiveNodeComponent {
  node_id: string
  display_name?: string
  label?: string
  subsystem_code?: string
  tsm_id?: string | number
  status_color?: string
  color_hex?: string
  status: "OK" | "WARNING" | "CRITICAL" | string
  metrics?: Record<string, any>
  active_alerts?: string[]
  active_alerts_count?: number
  latest_error?: string
  tooltip_info?: {
    recommended_action?: string
    technical_description?: string
  }
}

export type InteractiveMapComponent = InteractiveNodeComponent

export interface InteractiveMapResponse {
  timestamp: string
  system_status: "OK" | "WARNING" | "CRITICAL" | string
  components: InteractiveMapComponent[]
  server_info?: ServerInfo
}

export interface PostRepairQA {
  z_alignment_passed: boolean
  phantom_iq_passed: boolean
  detector_flatfield_calibrated: boolean
  qa_sign_off_by?: string
  resolution_type?: string
}

export interface TicketATREC {
  ticket_id: string
  created_at: string
  updated_at: string
  tsm_subsystem_id: number
  severity?: "WARNING" | "MAJOR" | "CRITICAL" | string
  source_error_code: string
  description: string
  assigned_technician: string
  status: "OPEN" | "IN_PROGRESS" | "PENDING_CALIBRATION" | "QA_VERIFIED" | "CLOSED"
  post_repair_qa: PostRepairQA
}

export interface LogEntry {
  sr_id?: string
  date: string
  timestamp_formatted?: string
  timestamp_epoch?: number
  ermes_code: string
  severity: string
  severity_code: number
  host: string
  process: string
  source_file: string
  source_line: number
  message: string
  device?: string
  serial_number?: string
  tube_health_index?: string
  accumulated_scans?: number
  slice_count?: number
  tube_heat_load?: string
}

export interface LogPagination {
  current_page: number
  total_pages: number
  total_records: number
  limit: number
  has_next: boolean
  has_prev: boolean
}

export interface PaginatedLogsResponse {
  data: LogEntry[]
  pagination: LogPagination
  server_info?: ServerInfo
}

export interface SSHTestResponse {
  success: boolean
  message: string
  data?: {
    server_info?: string
    ssh_host?: string
    ssh_port?: number
    ssh_user?: string
    ssh_mode?: string
    server_id?: number
    server_name?: string
  }
  raw_output?: string
  server_info?: {
    host?: string
    port?: number
    user?: string
  }
}

export type EquipmentModality = "CT" | "MRI" | "XR" | "ANGIO" | string

export interface ServerConfig {
  id: number
  name: string
  ssh_host: string
  ssh_port: number
  ssh_user: string
  ssh_password?: string
  ssh_key_path?: string
  ssh_key_passphrase?: string
  ssh_mode?: "standard" | "legacy" | string
  remote_log_path: string
  server_port?: string
  modality?: EquipmentModality
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface ATRECInitialData {
  subsystem_id: number
  severity?: "WARNING" | "MAJOR" | "CRITICAL" | string
  error_code: string
  description: string
  source_log_id?: string
}

// -------------------------------------------------------------
// Auditoría de Sincronización y Snapshots en Base de Datos (PostgreSQL)
// -------------------------------------------------------------
export interface LogFileSyncStatus {
  id: number
  server_id: number
  filename: string
  file_path: string
  file_size: string
  file_mod_time: string
  file_checksum: string
  last_lines_read: number
  total_records_parsed: number
  new_records_inserted: number
  created_at: string
  updated_at: string
}

export interface HardwareTelemetrySnapshot {
  id: number
  server_id: number
  recorded_at: string
  tube_status: string
  accumulated_mas: number
  usage_percentage_tube: number
  anode_temp_celsius: number
  anode_thermal_mhu: number
  cooling_delay_sec: number
  gantry_status: string
  accumulated_revolutions: number
  usage_percentage_gantry: number
  rotation_speed_rpm: number
  emergency_stop_triggered: boolean
}


// -------------------------------------------------------------
// Resonador Magnético (MRI) GE LX/Mx 1.5T
// -------------------------------------------------------------

export interface PCFTRecord {
  datetime: string
  timestamp: string
  epoch: number
  temperature_celsius: number
  fan_status: number
  shutdown_event: number
  protection_enabled: number
  fan_stopped: boolean
  thermal_warning: boolean
  thermal_alarm: boolean
}

export interface PCFTSummary {
  current_temp_celsius: number
  min_temp_celsius: number
  max_temp_celsius: number
  avg_temp_celsius: number
  current_fan_status: "ACTIVE" | "STOPPED" | string
  fan_faults_count: number
  shutdown_count: number
  overall_thermal_status: "NORMAL" | "WARNING" | "CRITICAL" | string
  total_readings: number
  latest_reading_time?: string
  recent_records?: PCFTRecord[]
  anomalies?: PCFTRecord[]
}

export interface MRIPrescanValues {
  center_frequency_hz: number
  center_frequency_mhz: number
  calculated_tesla: number
  transmit_gain_db: number
  analog_receive_gain_db: number
  digital_receive_gain_db: number
  x_shim: number
  y_shim: number
  z_shim: number
  receiver_noise_std_dev?: number[]
  avg_noise_std_dev: number
}

export interface MRIScanEvent {
  timestamp: string
  date: string
  event_type: "NEW_PATIENT" | "LOAD_PROTOCOL" | "PSD_SELECT" | "COIL_SELECT" | "PRESCAN" | "SCAN_START" | "SCAN_STOP" | "END_EXAM" | string
  protocol_name?: string
  anatomical_site?: string
  psd_name?: string
  coil_name?: string
  coil_code?: string
  prescan?: MRIPrescanValues
  sequence_number?: number
  scanned_images?: number
  reconned_images?: number
  status?: number
  message?: string
}

export interface MRISessionSummary {
  total_patients_examined: number
  total_protocols_loaded: number
  total_scans_executed: number
  successful_scans: number
  failed_scans: number
  last_prescan: MRIPrescanValues
  active_psd: string
  active_coil: string
  recent_events?: MRIScanEvent[]
}

export interface MRICoilEvent {
  datetime: string
  timestamp?: string
  epoch: number
  connector: "TOP" | "BOTTOM" | "A" | "B" | string
  status: "OUT" | "IN" | "ID" | "VALID" | string
  bte?: string
  bte_serial_id?: string
  coil_id?: string
  coil_model?: string
  is_validated: boolean
  is_connected: boolean
}

export interface MRICoilsSummary {
  active_coils_by_port: Record<string, string>
  total_events: number
  validations_count: number
  faults_detected: string[]
  recent_events?: MRICoilEvent[]
}

export interface PSDSyserrRecord {
  timestamp: string
  epoch: number
  fse_release: string
  compiler_version: string
  source_file: string
  line_number: number
  error_code: number
  variable_name: string
  message: string
  clinical_impact: string
}

export interface PSDSyserrSummary {
  total_errors: number
  unique_variables: number
  top_failing_cvs: Record<string, number>
  critical_impact_cvs: string[]
  recent_errors?: PSDSyserrRecord[]
}

export interface MRINoiseRecord {
  datetime: string
  timestamp?: string
  event: string
  thresholds: string[]
  counters: string[]
  differences: string[]
  has_rf_interference: boolean
}

export interface MRINoiseSummary {
  total_checks: number
  rf_interference_count: number
  faraday_cage_shielding: "INTEGRITY_VERIFIED" | "LEAK_DETECTED" | string
  recent_records?: MRINoiseRecord[]
}

export interface MRIRemoteAccessRecord {
  datetime: string
  display: string
  client_ip: string
  request_command: string
  tool_category: string
  tool_description: string
}

export interface MRIImageSeriesRecord {
  datetime: string
  frames_count: number
  frame_size_bytes: number
  total_bytes: number
  storage_pool: string
}

export interface MRISummaryResponse {
  modality: "MRI"
  scanner_model: string
  software_release: string
  static_field_tesla: number
  larmor_frequency_mhz: number
  overall_status: "OPTIMAL" | "WARNING" | "CRITICAL" | string
  thermal_cabinet: PCFTSummary
  active_coils: Record<string, string>
  faraday_shielding: string
  rf_interference_alerts: number
  total_patients_examined: number
  total_scans_executed: number
  successful_scans: number
  last_prescan: MRIPrescanValues
  epic_sequence_errors_count: number
  top_failing_cvs: Record<string, number>
  recent_remote_operations: number
  timestamp: string
  server_info?: Record<string, any>
}
