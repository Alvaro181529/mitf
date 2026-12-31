package database

// FieldServiceMigrationSQL define el esquema relacional de US-18, US-19 y US-20 en PostgreSQL.
// Todas las marcas de tiempo se almacenan en UTC mediante TIMESTAMP WITH TIME ZONE.
const FieldServiceMigrationSQL = `
	-- =====================================================================
	-- US-18: Usuarios y Sesiones Revocables (RBAC 6 roles)
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS users (
		id BIGSERIAL PRIMARY KEY,
		username VARCHAR(100) NOT NULL UNIQUE,
		email VARCHAR(255) NOT NULL UNIQUE,
		full_name VARCHAR(200) NOT NULL,
		role VARCHAR(50) NOT NULL CHECK (role IN ('superadmin', 'direccion', 'campo', 'continuidad', 'nivel2', 'desarrollo', 'externo')),
		organization VARCHAR(150) NOT NULL DEFAULT 'SIGNA',
		password_hash VARCHAR(255) NOT NULL,
		is_active BOOLEAN NOT NULL DEFAULT true,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
	ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'direccion', 'campo', 'continuidad', 'nivel2', 'desarrollo', 'externo'));
	CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
	CREATE INDEX IF NOT EXISTS idx_users_active ON users(is_active);

	CREATE TABLE IF NOT EXISTS user_sessions (
		id VARCHAR(64) PRIMARY KEY,
		user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		token_hash VARCHAR(64) NOT NULL UNIQUE,
		expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
		revoked_at TIMESTAMP WITH TIME ZONE,
		user_agent VARCHAR(500) DEFAULT '',
		ip_address VARCHAR(100) DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_user_sessions_user_id ON user_sessions(user_id);
	CREATE INDEX IF NOT EXISTS idx_user_sessions_expires_at ON user_sessions(expires_at);

	-- =====================================================================
	-- US-19: Catálogo de Activos (vinculable a server_configs CT/MRI)
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS assets (
		id BIGSERIAL PRIMARY KEY,
		asset_code VARCHAR(80) NOT NULL UNIQUE,
		site VARCHAR(200) NOT NULL,
		client_name VARCHAR(200) NOT NULL DEFAULT 'SIGNA',
		modality VARCHAR(50) NOT NULL DEFAULT 'CT',
		manufacturer VARCHAR(120) NOT NULL,
		model VARCHAR(150) NOT NULL,
		serial_number VARCHAR(120) NOT NULL DEFAULT '',
		operational_status VARCHAR(40) NOT NULL DEFAULT 'OPERATIONAL',
		server_config_id BIGINT REFERENCES server_configs(id) ON DELETE SET NULL,
		location_detail VARCHAR(255) DEFAULT '',
		notes TEXT DEFAULT '',
		is_active BOOLEAN NOT NULL DEFAULT true,
		created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_assets_modality ON assets(modality);
	CREATE INDEX IF NOT EXISTS idx_assets_manufacturer ON assets(manufacturer);
	CREATE INDEX IF NOT EXISTS idx_assets_site ON assets(site);
	CREATE INDEX IF NOT EXISTS idx_assets_server_config_id ON assets(server_config_id);
	CREATE INDEX IF NOT EXISTS idx_assets_status ON assets(operational_status);

	-- =====================================================================
	-- US-19: Órdenes de Trabajo (work_orders) e Intervenciones (interventions)
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS work_orders (
		id BIGSERIAL PRIMARY KEY,
		code VARCHAR(50) NOT NULL UNIQUE,
		asset_id BIGINT REFERENCES assets(id) ON DELETE SET NULL,
		site VARCHAR(200) NOT NULL DEFAULT '',
		client_name VARCHAR(200) NOT NULL DEFAULT 'SIGNA',
		modality VARCHAR(50) NOT NULL DEFAULT 'CT',
		manufacturer VARCHAR(120) NOT NULL DEFAULT '',
		model VARCHAR(150) NOT NULL DEFAULT '',
		serial_number VARCHAR(120) NOT NULL DEFAULT '',
		origin VARCHAR(30) NOT NULL DEFAULT 'manual',
		source_incident_id VARCHAR(120) DEFAULT '',
		source_file VARCHAR(255) DEFAULT '',
		source_sha256 VARCHAR(64) DEFAULT '',
		source_log_ref VARCHAR(255) DEFAULT '',
		title VARCHAR(255) NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		fault_code VARCHAR(100) DEFAULT '',
		priority VARCHAR(10) NOT NULL DEFAULT 'P3',
		operational_status VARCHAR(40) NOT NULL DEFAULT 'DEGRADED',
		status VARCHAR(40) NOT NULL DEFAULT 'recibida',
		primary_assignee_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		backup_assignee_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		external_assignee_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		next_action TEXT DEFAULT '',
		due_at TIMESTAMP WITH TIME ZONE,
		version INTEGER NOT NULL DEFAULT 1,
		idempotency_key VARCHAR(128) UNIQUE,
		created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		closed_at TIMESTAMP WITH TIME ZONE
	);
	ALTER TABLE work_orders ALTER COLUMN asset_id DROP NOT NULL;
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS site VARCHAR(200) NOT NULL DEFAULT '';
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS client_name VARCHAR(200) NOT NULL DEFAULT 'SIGNA';
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS modality VARCHAR(50) NOT NULL DEFAULT 'CT';
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS manufacturer VARCHAR(120) NOT NULL DEFAULT '';
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS model VARCHAR(150) NOT NULL DEFAULT '';
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS serial_number VARCHAR(120) NOT NULL DEFAULT '';
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS source_incident_id VARCHAR(120) DEFAULT '';
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS source_file VARCHAR(255) DEFAULT '';
	ALTER TABLE work_orders ADD COLUMN IF NOT EXISTS source_sha256 VARCHAR(64) DEFAULT '';
	CREATE INDEX IF NOT EXISTS idx_work_orders_origin ON work_orders(origin);
	CREATE INDEX IF NOT EXISTS idx_work_orders_asset_id ON work_orders(asset_id);
	CREATE INDEX IF NOT EXISTS idx_work_orders_status ON work_orders(status);
	CREATE INDEX IF NOT EXISTS idx_work_orders_priority ON work_orders(priority);
	CREATE INDEX IF NOT EXISTS idx_work_orders_due_at ON work_orders(due_at);
	CREATE INDEX IF NOT EXISTS idx_work_orders_primary_assignee ON work_orders(primary_assignee_id);
	CREATE INDEX IF NOT EXISTS idx_work_orders_external_assignee ON work_orders(external_assignee_id);

	CREATE TABLE IF NOT EXISTS interventions (
		id BIGSERIAL PRIMARY KEY,
		work_order_id BIGINT NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
		author_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		type VARCHAR(40) NOT NULL DEFAULT 'observacion',
		description TEXT NOT NULL,
		result TEXT DEFAULT '',
		next_action TEXT DEFAULT '',
		next_due_at TIMESTAMP WITH TIME ZONE,
		evidence_justification TEXT DEFAULT '',
		idempotency_key VARCHAR(128) UNIQUE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	ALTER TABLE interventions ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(128) UNIQUE;
	CREATE INDEX IF NOT EXISTS idx_interventions_work_order_id ON interventions(work_order_id);
	CREATE INDEX IF NOT EXISTS idx_interventions_author_id ON interventions(author_id);
	CREATE INDEX IF NOT EXISTS idx_interventions_created_at ON interventions(created_at DESC);

	-- =====================================================================
	-- US-25: Asignaciones y Relevos Formales con Aceptación Explícita
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS work_order_assignments (
		id BIGSERIAL PRIMARY KEY,
		work_order_id BIGINT NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
		action_type VARCHAR(30) NOT NULL DEFAULT 'handoff',
		from_primary_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		to_primary_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		backup_assignee_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		requested_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		status VARCHAR(30) NOT NULL DEFAULT 'pending',
		handoff_notes TEXT DEFAULT '',
		pending_tools TEXT DEFAULT '',
		equipment_conditions TEXT DEFAULT '',
		safety_restrictions TEXT DEFAULT '',
		response_notes TEXT DEFAULT '',
		responded_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
		responded_at TIMESTAMP WITH TIME ZONE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_wo_assignments_wo ON work_order_assignments(work_order_id);
	CREATE INDEX IF NOT EXISTS idx_wo_assignments_status ON work_order_assignments(status);
	CREATE INDEX IF NOT EXISTS idx_wo_assignments_to_primary ON work_order_assignments(to_primary_id);

	-- =====================================================================
	-- US-26: Escalamiento Técnico (Daniel / SERVITRONIC) y Temporizadores P1–P4
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS escalation_policies (
		priority VARCHAR(10) PRIMARY KEY CHECK (priority IN ('P1', 'P2', 'P3', 'P4')),
		response_minutes INTEGER NOT NULL CHECK (response_minutes > 0),
		escalation_minutes INTEGER NOT NULL CHECK (escalation_minutes > 0),
		auto_escalate_ge_philips BOOLEAN NOT NULL DEFAULT true,
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);

	CREATE TABLE IF NOT EXISTS work_order_escalations (
		id BIGSERIAL PRIMARY KEY,
		work_order_id BIGINT NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
		level VARCHAR(30) NOT NULL CHECK (level IN ('nivel2', 'externo')),
		trigger_type VARCHAR(40) NOT NULL DEFAULT 'manual',
		target_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		requested_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		reason TEXT NOT NULL,
		previous_tests_summary TEXT DEFAULT '',
		question TEXT DEFAULT '',
		shared_attachment_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
		status VARCHAR(30) NOT NULL DEFAULT 'open',
		response_text TEXT DEFAULT '',
		responded_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
		responded_at TIMESTAMP WITH TIME ZONE,
		acknowledged_at TIMESTAMP WITH TIME ZONE,
		suspension_reason TEXT DEFAULT '',
		alert_dedup_key VARCHAR(160) UNIQUE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_wo_escalations_wo ON work_order_escalations(work_order_id);
	CREATE INDEX IF NOT EXISTS idx_wo_escalations_target ON work_order_escalations(target_user_id);
	CREATE INDEX IF NOT EXISTS idx_wo_escalations_status ON work_order_escalations(status);

	CREATE TABLE IF NOT EXISTS escalation_alerts (
		id BIGSERIAL PRIMARY KEY,
		work_order_id BIGINT NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
		alert_type VARCHAR(50) NOT NULL,
		dedup_key VARCHAR(180) NOT NULL UNIQUE,
		target_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		message TEXT NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_escalation_alerts_wo ON escalation_alerts(work_order_id);

	-- =====================================================================
	-- US-27: Mesa Técnica — Consultas, Confirmación de Lectura y Opiniones
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS consultations (
		id BIGSERIAL PRIMARY KEY,
		work_order_id BIGINT NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
		created_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		question TEXT NOT NULL,
		proposal TEXT DEFAULT '',
		alternatives_json JSONB NOT NULL DEFAULT '[]'::jsonb,
		rationale TEXT DEFAULT '',
		risks TEXT DEFAULT '',
		evidence_attachment_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
		due_at TIMESTAMP WITH TIME ZONE,
		status VARCHAR(30) NOT NULL DEFAULT 'open',
		resolution_notes TEXT DEFAULT '',
		resolved_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
		resolved_at TIMESTAMP WITH TIME ZONE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_consultations_wo ON consultations(work_order_id);
	CREATE INDEX IF NOT EXISTS idx_consultations_status ON consultations(status);

	CREATE TABLE IF NOT EXISTS consultation_participants (
		id BIGSERIAL PRIMARY KEY,
		consultation_id BIGINT NOT NULL REFERENCES consultations(id) ON DELETE CASCADE,
		user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		notified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		acknowledged_at TIMESTAMP WITH TIME ZONE,
		latest_stance VARCHAR(30) NOT NULL DEFAULT 'pendiente',
		last_responded_at TIMESTAMP WITH TIME ZONE,
		UNIQUE (consultation_id, user_id)
	);
	CREATE INDEX IF NOT EXISTS idx_consultation_participants_user ON consultation_participants(user_id);

	CREATE TABLE IF NOT EXISTS consultation_opinions (
		id BIGSERIAL PRIMARY KEY,
		consultation_id BIGINT NOT NULL REFERENCES consultations(id) ON DELETE CASCADE,
		author_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		stance VARCHAR(30) NOT NULL CHECK (stance IN ('conforme', 'discrepancia', 'alternativa', 'pendiente')),
		rationale TEXT DEFAULT '',
		alternative_proposal TEXT DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_consultation_opinions_consultation ON consultation_opinions(consultation_id);

	-- =====================================================================
	-- US-28: Decisiones Versionadas y Autoridad Delegada (AC03)
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS delegation_settings (
		id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
		active BOOLEAN NOT NULL DEFAULT false,
		activated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
		reason TEXT DEFAULT '',
		valid_until TIMESTAMP WITH TIME ZONE,
		technical_limit_notes TEXT DEFAULT 'Intervenciones técnicas estándar dentro de inventario; sin compras ni compromisos comerciales.',
		economic_limit_notes TEXT DEFAULT 'Compras, repuestos y compromisos comerciales requieren autorización expresa de Dirección.',
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);

	CREATE TABLE IF NOT EXISTS decisions (
		id BIGSERIAL PRIMARY KEY,
		work_order_id BIGINT NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
		consultation_id BIGINT REFERENCES consultations(id) ON DELETE SET NULL,
		version INT NOT NULL DEFAULT 1,
		proposal TEXT NOT NULL,
		scope VARCHAR(30) NOT NULL DEFAULT 'tecnica' CHECK (scope IN ('tecnica', 'economica', 'excepcion')),
		conditions TEXT DEFAULT '',
		verification_criteria TEXT DEFAULT '',
		executor_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		execution_due_at TIMESTAMP WITH TIME ZONE,
		requires_financial_auth BOOLEAN NOT NULL DEFAULT false,
		delegation_used BOOLEAN NOT NULL DEFAULT false,
		status VARCHAR(40) NOT NULL DEFAULT 'pending_approval',
		created_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		resolved_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
		resolved_at TIMESTAMP WITH TIME ZONE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_decisions_wo ON decisions(work_order_id);
	CREATE INDEX IF NOT EXISTS idx_decisions_status ON decisions(status);

	CREATE TABLE IF NOT EXISTS decision_approvals (
		id BIGSERIAL PRIMARY KEY,
		decision_id BIGINT NOT NULL REFERENCES decisions(id) ON DELETE CASCADE,
		decision_version INT NOT NULL,
		approver_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		resolution VARCHAR(20) NOT NULL CHECK (resolution IN ('approved', 'rejected')),
		comment TEXT DEFAULT '',
		delegated BOOLEAN NOT NULL DEFAULT false,
		invalidated BOOLEAN NOT NULL DEFAULT false,
		invalidated_reason TEXT DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_decision_approvals_decision ON decision_approvals(decision_id);

	-- =====================================================================
	-- US-29: Bandeja de Notificaciones Internas
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS internal_notifications (
		id BIGSERIAL PRIMARY KEY,
		user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		category VARCHAR(40) NOT NULL DEFAULT 'system',
		severity VARCHAR(20) NOT NULL DEFAULT 'info',
		title VARCHAR(200) NOT NULL,
		message TEXT NOT NULL,
		entity_type VARCHAR(60) DEFAULT '',
		entity_id VARCHAR(80) DEFAULT '',
		work_order_id BIGINT REFERENCES work_orders(id) ON DELETE SET NULL,
		link_path VARCHAR(255) DEFAULT '',
		is_read BOOLEAN NOT NULL DEFAULT false,
		read_at TIMESTAMP WITH TIME ZONE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_internal_notifications_user ON internal_notifications(user_id, is_read, created_at DESC);

	-- =====================================================================
	-- US-30: Biblioteca de Procedimientos Versionados y Pasos por OT (AC06)
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS technical_guides (
		id BIGSERIAL PRIMARY KEY,
		reference_code VARCHAR(80) NOT NULL UNIQUE,
		manufacturer VARCHAR(120) NOT NULL,
		model VARCHAR(150) NOT NULL,
		modality VARCHAR(40) NOT NULL DEFAULT 'CT',
		subsystem VARCHAR(180) NOT NULL,
		fault_codes_json JSONB NOT NULL DEFAULT '[]'::jsonb,
		symptom TEXT NOT NULL,
		created_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_technical_guides_mfg_model ON technical_guides(manufacturer, model);

	CREATE TABLE IF NOT EXISTS guide_versions (
		id BIGSERIAL PRIMARY KEY,
		guide_id BIGINT NOT NULL REFERENCES technical_guides(id) ON DELETE CASCADE,
		revision INT NOT NULL DEFAULT 1,
		status VARCHAR(30) NOT NULL DEFAULT 'borrador' CHECK (status IN ('borrador', 'en_revision', 'validado', 'archivado')),
		scope TEXT DEFAULT '',
		safety_prerequisites TEXT DEFAULT '',
		tools_required TEXT DEFAULT '',
		steps_json JSONB NOT NULL DEFAULT '[]'::jsonb,
		manual_reference TEXT DEFAULT '',
		confirmed_solution TEXT DEFAULT '',
		source_work_order_id BIGINT REFERENCES work_orders(id) ON DELETE SET NULL,
		author_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		reviewer_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		review_notes TEXT DEFAULT '',
		reviewed_at TIMESTAMP WITH TIME ZONE,
		validated_at TIMESTAMP WITH TIME ZONE,
		archived_at TIMESTAMP WITH TIME ZONE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		UNIQUE (guide_id, revision)
	);
	CREATE INDEX IF NOT EXISTS idx_guide_versions_guide ON guide_versions(guide_id, revision DESC);
	CREATE INDEX IF NOT EXISTS idx_guide_versions_status ON guide_versions(status);

	CREATE TABLE IF NOT EXISTS ticket_guide_links (
		id BIGSERIAL PRIMARY KEY,
		work_order_id BIGINT NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
		guide_id BIGINT NOT NULL REFERENCES technical_guides(id) ON DELETE RESTRICT,
		guide_version_id BIGINT NOT NULL REFERENCES guide_versions(id) ON DELETE RESTRICT,
		linked_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		linked_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
		UNIQUE (work_order_id, guide_version_id)
	);
	CREATE INDEX IF NOT EXISTS idx_ticket_guide_links_wo ON ticket_guide_links(work_order_id);

	CREATE TABLE IF NOT EXISTS ticket_guide_steps (
		id BIGSERIAL PRIMARY KEY,
		work_order_id BIGINT NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
		guide_version_id BIGINT NOT NULL REFERENCES guide_versions(id) ON DELETE RESTRICT,
		step_number INT NOT NULL,
		outcome VARCHAR(30) NOT NULL DEFAULT 'pendiente' CHECK (outcome IN ('pendiente', 'confirmado', 'no_conforme', 'inconcluso', 'no_aplicable')),
		notes TEXT DEFAULT '',
		evidence_attachment_id VARCHAR(64) DEFAULT '',
		intervention_id BIGINT REFERENCES interventions(id) ON DELETE SET NULL,
		recorded_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
		recorded_at TIMESTAMP WITH TIME ZONE,
		UNIQUE (work_order_id, guide_version_id, step_number)
	);
	CREATE INDEX IF NOT EXISTS idx_ticket_guide_steps_wo ON ticket_guide_steps(work_order_id, guide_version_id);

	-- =====================================================================
	-- US-20: Almacenamiento Privado de Evidencias (attachments)
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS attachments (
		id VARCHAR(64) PRIMARY KEY,
		work_order_id BIGINT REFERENCES work_orders(id) ON DELETE SET NULL,
		intervention_id BIGINT REFERENCES interventions(id) ON DELETE SET NULL,
		asset_id BIGINT REFERENCES assets(id) ON DELETE SET NULL,
		original_name VARCHAR(255) NOT NULL,
		safe_filename VARCHAR(255) NOT NULL,
		mime_type VARCHAR(120) NOT NULL,
		size_bytes BIGINT NOT NULL CHECK (size_bytes >= 0),
		sha256 VARCHAR(64) NOT NULL,
		storage_key VARCHAR(500) NOT NULL UNIQUE,
		uploaded_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		shared_with_external BOOLEAN NOT NULL DEFAULT false,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_attachments_work_order_id ON attachments(work_order_id);
	CREATE INDEX IF NOT EXISTS idx_attachments_intervention_id ON attachments(intervention_id);
	CREATE INDEX IF NOT EXISTS idx_attachments_asset_id ON attachments(asset_id);
	CREATE INDEX IF NOT EXISTS idx_attachments_uploaded_by ON attachments(uploaded_by);
	CREATE INDEX IF NOT EXISTS idx_attachments_sha256 ON attachments(sha256);

	-- =====================================================================
	-- US-19: Auditoría Inmutable (audit_events, append-only en UTC)
	-- =====================================================================
	CREATE TABLE IF NOT EXISTS audit_events (
		id BIGSERIAL PRIMARY KEY,
		actor_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
		actor_username VARCHAR(100) DEFAULT '',
		actor_role VARCHAR(50) DEFAULT '',
		entity_type VARCHAR(80) NOT NULL,
		entity_id VARCHAR(120) NOT NULL,
		action VARCHAR(80) NOT NULL,
		changes_json JSONB NOT NULL DEFAULT '{}'::jsonb,
		ip_address VARCHAR(100) DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
	);
	CREATE INDEX IF NOT EXISTS idx_audit_events_entity ON audit_events(entity_type, entity_id);
	CREATE INDEX IF NOT EXISTS idx_audit_events_actor ON audit_events(actor_user_id);
	CREATE INDEX IF NOT EXISTS idx_audit_events_created_at ON audit_events(created_at DESC);
`
