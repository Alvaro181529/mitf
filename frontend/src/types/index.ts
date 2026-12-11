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

export interface MRILogStats {
  total_records: number
  critical_count: number
  warning_count: number
  info_count: number
  multicoil_faults_count: number
  prescan_failures_count: number
  table_interlocks_count: number
  scan_counter_events: number
  total_successful_scans: number
  total_failed_scans: number
  last_software_version?: string
}

export interface LogFileInfo {
  name: string
  full_path: string
  size: string
  mod_time: string
}

export type AlarmCategory = "CRITICAL" | "MAJOR" | "MINOR" | "WARNING" | "INFO" | string

export interface AlarmCategoryCounts {
  total_records: number
  total_alarms: number
  distinct_codes: number
  critical: number
  major: number
  minor: number
  warning: number
  info: number
}

export interface FileTraceMeta {
  filename: string
  file_sha256: string
  total_bytes: number
  total_lines: number
  total_records: number
  distinct_codes: number
  first_timestamp?: string
  last_timestamp?: string
  first_epoch?: number
  last_epoch?: number
  timezone_status: string
  mitf_version: string
}

export interface LogEntry {
  sr_id?: string
  date: string
  timestamp?: string
  timestamp_iso?: string
  timestamp_formatted?: string
  timestamp_raw?: string
  timestamp_epoch?: number
  epoch?: number
  event_seq?: number
  timezone_status?: string
  ermes_code: string
  severity: string
  severity_code: number
  // US-01 / US-03: Severidad original GE y 4 categorías de alarma
  exception_class?: string
  original_severity?: string
  system_function?: string
  alarm_category?: AlarmCategory
  alarm_category_label?: string
  is_alarm?: boolean
  alarm_rule_reason?: string
  host: string
  process: string
  source_file: string
  source_line?: number
  message: string
  device?: string
  serial_number?: string
  tube_health_index?: string
  accumulated_scans?: number | string
  slice_count?: number
  total_slice_count?: string
  tube_heat_load?: string
  // US-01: Trazabilidad forense al archivo fuente
  source_filename?: string
  file_sha256?: string
  line_start?: number
  line_end?: number
  byte_offset?: number
  byte_length?: number
  raw_block?: string
  // US-02: Contexto clínico y evidencia técnica extraída
  scan_type?: string
  scan_mode?: string
  exam_number?: string
  series_number?: string
  scan_number?: string
  exam_series_scan?: string
  scan_seq_id?: string
  protocol?: string
  channel?: string
  motor_position?: number
  encoder_position?: number
  target_position?: number
  requested_bytes?: number
  requested_images?: number
  allocated_images?: number
  completed_images?: number
  // Campos enriquecidos MRI (gesys_lx-mr.log)
  modality_tag?: string
  mri_category?: string
  multicoil_channel?: string
  multicoil_current?: string
  multicoil_mask?: string
  prescan_status?: string
  successful_scans?: number
  failed_scans?: number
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
  server_info?: ServerInfo & { current_file?: string; modality?: string }
  current_file?: string
  mri_stats?: MRILogStats
  file_meta?: FileTraceMeta
  alarm_summary?: AlarmCategoryCounts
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


export interface AutoTableRecord {
  raw_line: string
  date_code: string
  datetime: string
  timestamp: string
  epoch: number
  status: "ON" | "OFF" | string
  duration_previous?: string
}

export interface AutoTableSummary {
  site_name: string
  current_status: "ON" | "OFF" | "UNKNOWN" | string
  last_event_time: string
  last_timestamp?: string
  total_events: number
  on_events_count: number
  off_events_count: number
  total_operating_hours: number
  last_session_hours: number
  scan_plane_ready: boolean
  safety_interlocks: string[]
  recent_records: AutoTableRecord[]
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
  auto_table_status?: string
  auto_table_site?: string
  timestamp: string
  server_info?: Record<string, any>
}


export interface MRIHardwareBoard {
  name: string
  location: string
  last_seen_date: string
  subsystem: string
}

export interface MRIConfigAuditEntry {
  hwo_file: string
  source_config_file: string
  source_mod_time: string
  changed: boolean
  status: "MODIFIED" | "VERIFIED" | string
}

export interface MRIHardwareMagnetSummary {
  magnet_strength_gauss: number
  magnet_strength_tesla: number
  larmor_frequency_mhz: number
  res_shim_power_sup: number
  cryo_mode: string
  governing_body: string
  utns_board_detected: boolean
  utns_board_name: string
  utns_board_slot: string
  utns_last_seen: string
  utns_config_override: string
  total_boards_detected: number
  gradient_coil_type: number
  gradient_coil_label: string
  grad_cont_irms_amps: number
  gradient_system_delay_us: number
  max_grad_shim: number
  gradient_update_time_us: number
  max_b1_peak: number
  rf_delay_us: number
  num_drfs: number
  max_rf_output_power_body_w: number
  max_rf_output_power_head_w: number
  max_rf_energy_body: number
  max_rf_energy_head: number
  max_rf_duty_cycle: number
  pm_full_scale_sar_body: number
  pm_full_scale_sar_head: number
  dbdt_normal_limit: number
  dbdt_first_control_limit: number
  dbdt_hardware_limit: number
  iso_vector_z: number
  table_limit: number
  recon_processors: number
  recon_memory: string
  recon_processor_type: string
  mr_config_path: string
  mr_config_last_modified: string
  mr_config_modified: boolean
  config_audits: MRIConfigAuditEntry[]
  hardware_boards: MRIHardwareBoard[]
}
export interface MRIMxTraceB1Factor {
  timestamp: string
  root_node: string
  max_b1_ut: number
  source_file: string
}

export interface MRIMxTracePrescanRecord {
  timestamp: string
  mode: string
  rf_coil?: string
  scan_plane?: string
  channels?: number
  gradient_coil_type?: number
  center_frequency_hz: number
  center_frequency_mhz: number
  calculated_tesla: number
  transmit_gain_db: number
  analog_receive_gain_db: number
  digital_receive_gain_db: number
  x_shim: number
  y_shim: number
  z_shim: number
  save_cf: boolean
  save_tg: boolean
  save_auto_shim: boolean
  save_rn: boolean
  receiver_noise_values?: number[]
  source_file: string
}

export interface MRIMxTraceSummary {
  last_max_b1_ut: number
  b1_factors: MRIMxTraceB1Factor[]
  last_valid_prescan?: MRIMxTracePrescanRecord
  last_rf_coil: string
  last_scan_plane: string
  last_channels: number
  last_gradient_coil_type: number
  last_receiver_noise: number[]
  prescan_history: MRIMxTracePrescanRecord[]
  total_smart_prescan_runs: number
  hws_gain_events_count: number
  source_files: string[]
}

export interface MRIPrescanTelemetryResponse {
  last_prescan: MRIPrescanValues
  prescan_source: string
  scn_source_files: string[]
  events: MRIScanEvent[]
  mx_trace: MRIMxTraceSummary
}
export interface MRICrashFileEntry {
  filename: string
  category: "TRACE_SC_EXCEPTION" | "VXWORKS_EXCEPTION" | "CORE_DUMP" | string
  size_bytes: number
  size_human: string
  mod_time: string
  epoch?: number
  process_name?: string
  signal?: number
  signal_name?: string
  pid?: number
  paired_file?: string
}

export interface MRIStackFrame {
  address: string
  symbol: string
  offset?: string
  call_target?: string
  raw_line: string
}

export interface MRIVxWorksExceptionDetail {
  generated_by: string
  faulted_task: string
  exception_type: string
  exception_vector: string
  program_counter: string
  machine_state_reg: string
  data_access_reg: string
  condition_reg: string
  dsisr: string
  nearest_symbol: string
  stack_trace: MRIStackFrame[]
  disassembly: string[]
  suspended_tasks: string[]
}

export interface MRITraceSectionSummary {
  name: string
  line_count: number
  error_count: number
}

export interface MRITraceMatchLine {
  line_number: number
  section: string
  content: string
  is_error: boolean
}

export interface MRICoreDumpDetail {
  process_name: string
  signal: number
  signal_name: string
  pid: number
  crash_time: string
  epoch: number
  elf_info: string
  extracted_strings: string[]
}

export interface MRICrashFileInspection {
  filename: string
  category: "TRACE_SC_EXCEPTION" | "VXWORKS_EXCEPTION" | "CORE_DUMP" | string
  trace_started_at?: string
  board_time?: string
  total_lines: number
  error_highlights: MRITraceMatchLine[]
  sections?: MRITraceSectionSummary[]
  vxworks_detail?: MRIVxWorksExceptionDetail
  core_dump_info?: MRICoreDumpDetail
  search_query?: string
  section_filter?: string
  search_matches: MRITraceMatchLine[]
  raw_excerpt: string
}

export interface MRICrashSummaryResponse {
  total_files: number
  trace_sc_exceptions_count: number
  vxworks_exceptions_count: number
  core_dumps_count: number
  latest_crash_time: string
  top_faulted_task?: string
  top_exception_type?: string
  top_nearest_symbol?: string
  files: MRICrashFileEntry[]
  recent_vxworks_preview?: MRIVxWorksExceptionDetail
}

// -------------------------------------------------------------
// Motor de Diagnóstico y Correlación CT99 (US-04 .. US-10)
// -------------------------------------------------------------
export interface CTDiagnosticThresholds {
  collimator_window_seconds: number
  image_reservation_window_seconds: number
  pdu_jedi_window_seconds: number
  clutch_recurrence_min_count: number
  operator_stop_window_seconds: number
  clutch_study_window_seconds: number
  top_raw_codes_limit: number
}

export interface RawCodeCountEntry {
  ermes_code: string
  count: number
  percentage: number
  alarm_category: AlarmCategory
  alarm_category_label: string
  is_alarm: boolean
  primary_host: string
  primary_process?: string
  exception_class?: string
  original_severity?: string
  first_timestamp?: string
  last_timestamp?: string
  sample_message?: string
}

export interface RawCountsSummary {
  total_raw_records: number
  distinct_codes: number
  deduplicated: boolean
  grouped_incidents_count: number
  methodological_note: string
  code_counts: RawCodeCountEntry[]
}

export interface IncidentEventRef {
  sr_id: string
  ermes_code: string
  timestamp: string
  timestamp_raw?: string
  epoch: number
  event_seq: number
  host: string
  process?: string
  system_function?: string
  source_file?: string
  source_filename?: string
  file_sha256?: string
  alarm_category: AlarmCategory
  alarm_category_label: string
  alarm_rule_reason?: string
  exception_class?: string
  original_severity?: string
  severity: string
  severity_code?: number
  exam_series_scan?: string
  exam_number?: string
  scan_type?: string
  scan_mode?: string
  protocol?: string
  scan_seq_id?: string
  channel?: string
  motor_position?: number
  encoder_position?: number
  target_position?: number
  requested_bytes?: number
  requested_images?: number
  allocated_images?: number
  completed_images?: number
  device?: string
  serial_number?: string
  line_start?: number
  line_end?: number
  byte_offset: number
  byte_length?: number
  message: string
  raw_block?: string
}

export interface CTDiagnosticIncident {
  id: string
  case_code: "MESA_EMBRAGUE" | "FILTRO_B_ABORTO" | "RESERVA_IMAGENES" | "PDU_JEDI" | string
  us_ref: string
  title: string
  alarm_category: AlarmCategory
  alarm_category_label: string
  detected: boolean
  episode_count: number
  related_events_count: number
  percentage_of_total: number
  time_window_start?: string
  time_window_end?: string
  first_epoch?: number
  last_epoch?: number
  exam_series_scan?: string
  impact: string
  hypothesis: string
  confirmation_status: string
  methodological_notes?: string[]
  evidence?: Record<string, unknown>
  manual_ref_id?: string
  manual_reference?: string
  related_events?: IncidentEventRef[]
}

export interface ClutchAnalysis {
  detected: boolean
  recurrent: boolean
  code_260134640_count: number
  code_260134642_count: number
  total_clutch_warnings: number
  percentage_of_total: number
  channels_detected: string[]
  first_timestamp?: string
  last_timestamp?: string
  impact: string
  hypothesis: string
  confirmation_status: string
  methodological_note: string
  manual_reference: string
  sample_events: IncidentEventRef[]
}

export interface FilterBEpisode {
  episode_id: string
  timestamp_start: string
  timestamp_end: string
  exam_series_scan?: string
  same_second_tie: boolean
  ordering_warning?: string
  motor_position?: number
  encoder_position?: number
  target_position?: number
  encoder_target_delta?: number
  motor_target_delta?: number
  has_filter_b_fault: boolean
  has_ccb_notification: boolean
  has_scan_abort: boolean
  codes_present: string[]
  impact: string
  hypothesis: string
  confirmation_status: string
  manual_reference: string
  events: IncidentEventRef[]
}

export interface FilterBAnalysis {
  detected: boolean
  total_episodes: number
  total_linked_events: number
  episodes: FilterBEpisode[]
}

export interface ImageReservationEpisode {
  episode_id: string
  timestamp_start: string
  timestamp_end: string
  exam_series_scan?: string
  requested_bytes?: number
  requested_images?: number
  allocated_images?: number
  codes_present: string[]
  sequence_complete: boolean
  impact: string
  hypothesis: string
  confirmation_status: string
  manual_reference: string
  events: IncidentEventRef[]
}

export interface ImageReservationAnalysis {
  detected: boolean
  total_episodes: number
  total_failed_events: number
  max_requested_bytes: number
  max_requested_images: number
  episodes: ImageReservationEpisode[]
}

export interface PDUJediEpisode {
  episode_id: string
  timestamp_start: string
  timestamp_end: string
  first_epoch: number
  last_epoch: number
  duration_seconds: number
  codes_present: string[]
  missing_codes: string[]
  complete_cascade: boolean
  has_kss_open: boolean
  has_dc_bus_error: boolean
  has_gate_supply_error: boolean
  has_hemit_error: boolean
  has_rotor_stop: boolean
  impact: string
  hypothesis: string
  confirmation_status: string
  manual_reference: string
  events: IncidentEventRef[]
}

export interface PDUJediAnalysis {
  detected: boolean
  total_episodes: number
  total_cascade_events: number
  episodes: PDUJediEpisode[]
}

export interface OperatorStopEpisode {
  episode_id: string
  timestamp_start: string
  timestamp_end: string
  exam_series_scan?: string
  has_pushbutton_260114056: boolean
  has_operator_abort_245279: boolean
  correlated_pair: boolean
  codes_present: string[]
  classification: "OPERATOR_STOP" | string
  classification_label: string
  events: IncidentEventRef[]
}

export interface CompletedStudyDuringClutch {
  exam_number: string
  protocol?: string
  scan_mode?: string
  completed_images: number
  timestamp: string
  epoch: number
  clutch_warnings_in_window: number
  clutch_warnings_total_in_log: number
  event: IncidentEventRef
}

export interface FalsePositiveControl {
  detected: boolean
  operator_stop_episodes_count: number
  correlated_operator_stops_count: number
  code_260114056_count: number
  code_245279_count: number
  operator_stops: OperatorStopEpisode[]
  completed_studies_count: number
  completed_studies_with_nearby_clutch_count: number
  completed_images_total: number
  completed_studies: CompletedStudyDuringClutch[]
  both_facts_preserved: boolean
  summary: string
  methodological_note: string
  manual_ref_id: string
  manual_reference: string
}

export interface GEManualReference {
  id: string
  case_code: string
  us_ref: string
  title: string
  manual_document: string
  section: string
  subsystem: string
  ermes_codes: string[]
  default_alarm_category: AlarmCategory
  impact_summary: string
  verification_guidance: string
  confirmation_required: boolean
}

export interface ThresholdDescriptor {
  key: string
  label: string
  value: number
  unit: string
  purpose: string
}

export interface CTKnowledgeBaseMeta {
  mitf_version: string
  ruleset_version: string
  primary_manual: string
  equipment_reference: string
  timezone_policy: string
  methodology_rules: string[]
  threshold_descriptors: ThresholdDescriptor[]
  manual_references: GEManualReference[]
}

export interface CTManualReferencesResponse {
  status: string
  generated_at: string
  knowledge_base: CTKnowledgeBaseMeta
}

export interface CTDiagnosticReport {
  status: string
  generated_at: string
  mitf_version: string
  thresholds: CTDiagnosticThresholds
  file_meta: FileTraceMeta
  alarm_summary: AlarmCategoryCounts
  raw_counts_summary: RawCountsSummary
  grouped_incidents: CTDiagnosticIncident[]
  cases: {
    mesa_embrague: ClutchAnalysis
    filtro_b_aborto: FilterBAnalysis
    reserva_imagenes: ImageReservationAnalysis
    pdu_jedi: PDUJediAnalysis
    control_falsos_positivos: FalsePositiveControl
  }
  knowledge_base: CTKnowledgeBaseMeta
  server_info?: ServerInfo
}
