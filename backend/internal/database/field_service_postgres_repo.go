package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"mitfv2/models"
)

// PostgresFieldServiceRepository implementa FieldServiceRepository sobre PostgreSQL (US-18..US-20).
type PostgresFieldServiceRepository struct {
	db *sql.DB
}

func NewPostgresFieldServiceRepository(db *sql.DB) *PostgresFieldServiceRepository {
	r := &PostgresFieldServiceRepository{db: db}
	if err := r.SeedDefaultData(); err != nil {
		log.Printf("[FIELD SERVICE SEED WARNING] %v", err)
	}
	return r
}

func (r *PostgresFieldServiceRepository) SeedDefaultData() error {
	var userCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount); err != nil {
		return err
	}
	if userCount == 0 {
		for _, spec := range DefaultSeedUsers() {
			hash, err := HashPassword(spec.Password)
			if err != nil {
				return err
			}
			_, err = r.db.Exec(`
				INSERT INTO users (username, email, full_name, role, organization, password_hash, is_active, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, true, $7, $7)
				ON CONFLICT (username) DO NOTHING
			`, strings.ToLower(spec.Username), strings.ToLower(spec.Email), spec.FullName, string(spec.Role), spec.Organization, hash, time.Now().UTC())
			if err != nil {
				return fmt.Errorf("error sembrando usuario %s: %w", spec.Username, err)
			}
		}
		log.Println("[AUTH SEED] Cuenta maestra y 6 usuarios iniciales RBAC (SIGNA) sembrados en PostgreSQL con bcrypt")
	} else {
		// Garantizar que la cuenta maestra configurada siempre exista en entornos ya inicializados
		if seeds := DefaultSeedUsers(); len(seeds) > 0 {
			master := seeds[0]
			if hash, err := HashPassword(master.Password); err == nil {
				_, _ = r.db.Exec(`
					INSERT INTO users (username, email, full_name, role, organization, password_hash, is_active, created_at, updated_at)
					VALUES ($1, $2, $3, $4, $5, $6, true, $7, $7)
					ON CONFLICT (username) DO UPDATE SET role = EXCLUDED.role, updated_at = EXCLUDED.updated_at
					WHERE users.role <> 'superadmin'
				`, strings.ToLower(master.Username), strings.ToLower(master.Email), master.FullName, string(master.Role), master.Organization, hash, time.Now().UTC())
			}
		}
	}

	var assetCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM assets").Scan(&assetCount); err != nil {
		return err
	}
	if assetCount == 0 {
		for _, a := range DefaultSeedAssets() {
			var srvID interface{}
			if a.ServerConfigID != nil {
				var exists bool
				_ = r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM server_configs WHERE id = $1)", *a.ServerConfigID).Scan(&exists)
				if exists {
					srvID = *a.ServerConfigID
				}
			}
			now := time.Now().UTC()
			_, err := r.db.Exec(`
				INSERT INTO assets (asset_code, site, client_name, modality, manufacturer, model, serial_number, operational_status, server_config_id, location_detail, notes, is_active, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, true, $12, $12)
				ON CONFLICT (asset_code) DO NOTHING
			`, a.AssetCode, a.Site, a.ClientName, a.Modality, a.Manufacturer, a.Model, a.SerialNumber, a.OperationalStatus, srvID, a.LocationDetail, a.Notes, now)
			if err != nil {
				log.Printf("[ASSET SEED WARNING] %s: %v", a.AssetCode, err)
			}
		}
	}

	// Sembrar políticas por defecto de temporizadores P1–P4 (US-26)
	for _, p := range models.DefaultEscalationPolicies() {
		_, _ = r.db.Exec(`
			INSERT INTO escalation_policies (priority, response_minutes, escalation_minutes, auto_escalate_ge_philips, updated_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (priority) DO NOTHING
		`, p.Priority, p.ResponseMinutes, p.EscalationMinutes, p.AutoEscalateGEPhilips, time.Now().UTC())
	}

	// Sembrar 5 guías técnicas validadas SIGNA (US-30)
	var guideCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM technical_guides").Scan(&guideCount); err == nil && guideCount == 0 {
		var authorID, reviewerID int64
		_ = r.db.QueryRow("SELECT id FROM users WHERE role = 'campo' ORDER BY id ASC LIMIT 1").Scan(&authorID)
		if authorID == 0 {
			_ = r.db.QueryRow("SELECT id FROM users ORDER BY id ASC LIMIT 1").Scan(&authorID)
		}
		_ = r.db.QueryRow("SELECT id FROM users WHERE role = 'nivel2' ORDER BY id ASC LIMIT 1").Scan(&reviewerID)
		if reviewerID == 0 {
			reviewerID = authorID
		}
		if authorID > 0 {
			now := time.Now().UTC()
			for _, spec := range DefaultSeedTechnicalGuides() {
				codesJSON, _ := json.Marshal(spec.Guide.FaultCodes)
				stepsJSON, _ := json.Marshal(spec.Version.Steps)
				var gid int64
				err := r.db.QueryRow(`
					INSERT INTO technical_guides (reference_code, manufacturer, model, modality, subsystem, fault_codes_json, symptom, created_by, created_at, updated_at)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$9)
					ON CONFLICT (reference_code) DO NOTHING
					RETURNING id
				`, spec.Guide.ReferenceCode, spec.Guide.Manufacturer, spec.Guide.Model, spec.Guide.Modality, spec.Guide.Subsystem, string(codesJSON), spec.Guide.Symptom, authorID, now).Scan(&gid)
				if err == nil && gid > 0 {
					_, _ = r.db.Exec(`
						INSERT INTO guide_versions (
							guide_id, revision, status, scope, safety_prerequisites, tools_required,
							steps_json, manual_reference, confirmed_solution, author_id, reviewer_id,
							reviewed_at, validated_at, created_at, updated_at
						) VALUES ($1, 1, 'validado', $2, $3, $4, $5, $6, $7, $8, $9, $10, $10, $10, $10)
					`, gid, spec.Version.Scope, spec.Version.SafetyPrerequisites, spec.Version.ToolsRequired,
						string(stepsJSON), spec.Version.ManualReference, spec.Version.ConfirmedSolution, authorID, reviewerID, now)
				}
			}
		}
	}
	return nil
}

func scanUser(row interface {
	Scan(dest ...interface{}) error
}) (*models.User, error) {
	var u models.User
	var roleStr string
	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.FullName, &roleStr,
		&u.Organization, &u.PasswordHash, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	u.Role = models.UserRole(roleStr)
	u.RoleLabel = models.RoleDisplayName(u.Role)
	u.CreatedAt = u.CreatedAt.UTC()
	u.UpdatedAt = u.UpdatedAt.UTC()
	return &u, nil
}

func (r *PostgresFieldServiceRepository) GetUserByIdentifier(identifier string) (*models.User, error) {
	key := strings.ToLower(strings.TrimSpace(identifier))
	row := r.db.QueryRow(`
		SELECT id, username, email, full_name, role, organization, password_hash, is_active, created_at, updated_at
		FROM users
		WHERE LOWER(username) = $1 OR LOWER(email) = $1
		LIMIT 1
	`, key)
	return scanUser(row)
}

func (r *PostgresFieldServiceRepository) GetUserByID(id int64) (*models.User, error) {
	row := r.db.QueryRow(`
		SELECT id, username, email, full_name, role, organization, password_hash, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id)
	return scanUser(row)
}

func (r *PostgresFieldServiceRepository) ListUsers() ([]models.User, error) {
	rows, err := r.db.Query(`
		SELECT id, username, email, full_name, role, organization, password_hash, is_active, created_at, updated_at
		FROM users
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) CreateUser(user *models.User) (*models.User, error) {
	now := time.Now().UTC()
	uname := strings.ToLower(strings.TrimSpace(user.Username))
	email := strings.ToLower(strings.TrimSpace(user.Email))
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO users (username, email, full_name, role, organization, password_hash, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
		RETURNING id
	`, uname, email, strings.TrimSpace(user.FullName), string(user.Role), strings.TrimSpace(user.Organization), user.PasswordHash, user.IsActive, now).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, fmt.Errorf("%w: usuario o correo ya registrado", ErrDuplicate)
		}
		return nil, err
	}
	return r.GetUserByID(id)
}

func (r *PostgresFieldServiceRepository) UpdateUser(id int64, fullName string, role models.UserRole, organization string, isActive *bool, newPasswordHash string) (*models.User, error) {
	u, err := r.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(fullName) != "" {
		u.FullName = strings.TrimSpace(fullName)
	}
	if role != "" {
		u.Role = role
	}
	if strings.TrimSpace(organization) != "" {
		u.Organization = strings.TrimSpace(organization)
	}
	if isActive != nil {
		u.IsActive = *isActive
	}
	if newPasswordHash != "" {
		u.PasswordHash = newPasswordHash
	}
	now := time.Now().UTC()
	_, err = r.db.Exec(`
		UPDATE users
		SET full_name = $1, role = $2, organization = $3, is_active = $4, password_hash = $5, updated_at = $6
		WHERE id = $7
	`, u.FullName, string(u.Role), u.Organization, u.IsActive, u.PasswordHash, now, id)
	if err != nil {
		return nil, err
	}
	return r.GetUserByID(id)
}

func (r *PostgresFieldServiceRepository) CreateSession(session *models.UserSession) error {
	_, err := r.db.Exec(`
		INSERT INTO user_sessions (id, user_id, token_hash, expires_at, user_agent, ip_address, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, session.ID, session.UserID, session.TokenHash, session.ExpiresAt.UTC(), session.UserAgent, session.IPAddress, session.CreatedAt.UTC())
	return err
}

func (r *PostgresFieldServiceRepository) GetActiveSessionByTokenHash(tokenHash string) (*models.UserSession, *models.User, error) {
	var s models.UserSession
	var u models.User
	var roleStr string
	var revoked sql.NullTime
	err := r.db.QueryRow(`
		SELECT s.id, s.user_id, s.token_hash, s.expires_at, s.revoked_at, s.user_agent, s.ip_address, s.created_at,
		       u.id, u.username, u.email, u.full_name, u.role, u.organization, u.password_hash, u.is_active, u.created_at, u.updated_at
		FROM user_sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > $2
		  AND u.is_active = true
		LIMIT 1
	`, tokenHash, time.Now().UTC()).Scan(
		&s.ID, &s.UserID, &s.TokenHash, &s.ExpiresAt, &revoked, &s.UserAgent, &s.IPAddress, &s.CreatedAt,
		&u.ID, &u.Username, &u.Email, &u.FullName, &roleStr, &u.Organization, &u.PasswordHash, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, ErrSessionInvalid
		}
		return nil, nil, err
	}
	if revoked.Valid {
		t := revoked.Time.UTC()
		s.RevokedAt = &t
	}
	s.ExpiresAt = s.ExpiresAt.UTC()
	s.CreatedAt = s.CreatedAt.UTC()
	u.Role = models.UserRole(roleStr)
	u.RoleLabel = models.RoleDisplayName(u.Role)
	u.CreatedAt = u.CreatedAt.UTC()
	u.UpdatedAt = u.UpdatedAt.UTC()
	return &s, &u, nil
}

func (r *PostgresFieldServiceRepository) RevokeSessionByTokenHash(tokenHash string) error {
	_, err := r.db.Exec(`
		UPDATE user_sessions SET revoked_at = $1 WHERE token_hash = $2 AND revoked_at IS NULL
	`, time.Now().UTC(), tokenHash)
	return err
}

func (r *PostgresFieldServiceRepository) RevokeAllUserSessions(userID int64) (int, error) {
	res, err := r.db.Exec(`
		UPDATE user_sessions SET revoked_at = $1 WHERE user_id = $2 AND revoked_at IS NULL
	`, time.Now().UTC(), userID)
	if err != nil {
		return 0, err
	}
	aff, _ := res.RowsAffected()
	return int(aff), nil
}

func (r *PostgresFieldServiceRepository) ListUserSessions(userID int64) ([]models.UserSession, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, token_hash, expires_at, revoked_at, user_agent, ip_address, created_at
		FROM user_sessions
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 20
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.UserSession{}
	for rows.Next() {
		var s models.UserSession
		var revoked sql.NullTime
		if err := rows.Scan(&s.ID, &s.UserID, &s.TokenHash, &s.ExpiresAt, &revoked, &s.UserAgent, &s.IPAddress, &s.CreatedAt); err != nil {
			return nil, err
		}
		if revoked.Valid {
			t := revoked.Time.UTC()
			s.RevokedAt = &t
		}
		s.ExpiresAt = s.ExpiresAt.UTC()
		s.CreatedAt = s.CreatedAt.UTC()
		out = append(out, s)
	}
	return out, nil
}

func scanAsset(row interface {
	Scan(dest ...interface{}) error
}) (*models.Asset, error) {
	var a models.Asset
	var srvID sql.NullInt64
	var createdBy sql.NullInt64
	err := row.Scan(
		&a.ID, &a.AssetCode, &a.Site, &a.ClientName, &a.Modality, &a.Manufacturer,
		&a.Model, &a.SerialNumber, &a.OperationalStatus, &srvID, &a.LocationDetail,
		&a.Notes, &a.IsActive, &createdBy, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if srvID.Valid {
		v := srvID.Int64
		a.ServerConfigID = &v
	}
	if createdBy.Valid {
		v := createdBy.Int64
		a.CreatedBy = &v
	}
	a.CreatedAt = a.CreatedAt.UTC()
	a.UpdatedAt = a.UpdatedAt.UTC()
	return &a, nil
}

func (r *PostgresFieldServiceRepository) ListAssets(filter AssetFilter) ([]models.Asset, error) {
	conds := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1

	if mod := strings.ToUpper(strings.TrimSpace(filter.Modality)); mod != "" {
		conds = append(conds, fmt.Sprintf("UPPER(modality) = $%d", argIdx))
		args = append(args, mod)
		argIdx++
	}
	if mfg := strings.TrimSpace(filter.Manufacturer); mfg != "" {
		conds = append(conds, fmt.Sprintf("manufacturer ILIKE $%d", argIdx))
		args = append(args, "%"+mfg+"%")
		argIdx++
	}
	if site := strings.TrimSpace(filter.Site); site != "" {
		conds = append(conds, fmt.Sprintf("site ILIKE $%d", argIdx))
		args = append(args, "%"+site+"%")
		argIdx++
	}
	if st := strings.ToUpper(strings.TrimSpace(filter.Status)); st != "" {
		conds = append(conds, fmt.Sprintf("UPPER(operational_status) = $%d", argIdx))
		args = append(args, st)
		argIdx++
	}
	if filter.ServerConfigID != nil {
		conds = append(conds, fmt.Sprintf("server_config_id = $%d", argIdx))
		args = append(args, *filter.ServerConfigID)
		argIdx++
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		conds = append(conds, fmt.Sprintf("(asset_code ILIKE $%d OR site ILIKE $%d OR client_name ILIKE $%d OR manufacturer ILIKE $%d OR model ILIKE $%d OR serial_number ILIKE $%d)", argIdx, argIdx, argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+q+"%")
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT id, asset_code, site, client_name, modality, manufacturer, model, serial_number,
		       operational_status, server_config_id, location_detail, notes, is_active, created_by, created_at, updated_at
		FROM assets
		WHERE %s
		ORDER BY id ASC
	`, strings.Join(conds, " AND "))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Asset{}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) GetAssetByID(id int64) (*models.Asset, error) {
	row := r.db.QueryRow(`
		SELECT id, asset_code, site, client_name, modality, manufacturer, model, serial_number,
		       operational_status, server_config_id, location_detail, notes, is_active, created_by, created_at, updated_at
		FROM assets
		WHERE id = $1
	`, id)
	return scanAsset(row)
}

func (r *PostgresFieldServiceRepository) CreateAsset(asset *models.Asset) (*models.Asset, error) {
	now := time.Now().UTC()
	code := strings.ToUpper(strings.TrimSpace(asset.AssetCode))
	status := strings.ToUpper(strings.TrimSpace(asset.OperationalStatus))
	if status == "" {
		status = "OPERATIONAL"
	}
	var srvID interface{}
	if asset.ServerConfigID != nil && *asset.ServerConfigID > 0 {
		srvID = *asset.ServerConfigID
	}
	var createdBy interface{}
	if asset.CreatedBy != nil && *asset.CreatedBy > 0 {
		createdBy = *asset.CreatedBy
	}
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO assets (asset_code, site, client_name, modality, manufacturer, model, serial_number, operational_status, server_config_id, location_detail, notes, is_active, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, true, $12, $13, $13)
		RETURNING id
	`, code, strings.TrimSpace(asset.Site), strings.TrimSpace(asset.ClientName), strings.ToUpper(strings.TrimSpace(asset.Modality)),
		strings.TrimSpace(asset.Manufacturer), strings.TrimSpace(asset.Model), strings.TrimSpace(asset.SerialNumber),
		status, srvID, asset.LocationDetail, asset.Notes, createdBy, now).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, fmt.Errorf("%w: el código de activo '%s' ya existe", ErrDuplicate, code)
		}
		return nil, err
	}
	return r.GetAssetByID(id)
}

func (r *PostgresFieldServiceRepository) UpdateAsset(id int64, patch *models.Asset) (*models.Asset, error) {
	existing, err := r.GetAssetByID(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(patch.Site) != "" {
		existing.Site = strings.TrimSpace(patch.Site)
	}
	if strings.TrimSpace(patch.ClientName) != "" {
		existing.ClientName = strings.TrimSpace(patch.ClientName)
	}
	if strings.TrimSpace(patch.Modality) != "" {
		existing.Modality = strings.ToUpper(strings.TrimSpace(patch.Modality))
	}
	if strings.TrimSpace(patch.Manufacturer) != "" {
		existing.Manufacturer = strings.TrimSpace(patch.Manufacturer)
	}
	if strings.TrimSpace(patch.Model) != "" {
		existing.Model = strings.TrimSpace(patch.Model)
	}
	if strings.TrimSpace(patch.SerialNumber) != "" {
		existing.SerialNumber = strings.TrimSpace(patch.SerialNumber)
	}
	if strings.TrimSpace(patch.OperationalStatus) != "" {
		existing.OperationalStatus = strings.ToUpper(strings.TrimSpace(patch.OperationalStatus))
	}
	if patch.ServerConfigID != nil {
		if *patch.ServerConfigID <= 0 {
			existing.ServerConfigID = nil
		} else {
			v := *patch.ServerConfigID
			existing.ServerConfigID = &v
		}
	}
	if patch.LocationDetail != "" {
		existing.LocationDetail = patch.LocationDetail
	}
	if patch.Notes != "" {
		existing.Notes = patch.Notes
	}

	var srvID interface{}
	if existing.ServerConfigID != nil && *existing.ServerConfigID > 0 {
		srvID = *existing.ServerConfigID
	}
	_, err = r.db.Exec(`
		UPDATE assets
		SET site = $1, client_name = $2, modality = $3, manufacturer = $4, model = $5,
		    serial_number = $6, operational_status = $7, server_config_id = $8,
		    location_detail = $9, notes = $10, updated_at = $11
		WHERE id = $12
	`, existing.Site, existing.ClientName, existing.Modality, existing.Manufacturer, existing.Model,
		existing.SerialNumber, existing.OperationalStatus, srvID, existing.LocationDetail, existing.Notes, time.Now().UTC(), id)
	if err != nil {
		return nil, err
	}
	return r.GetAssetByID(id)
}

func sqlNullInt64(v int64) interface{} {
	if v <= 0 {
		return nil
	}
	return v
}

const workOrderSelectCols = `
	w.id, w.code, w.asset_id, COALESCE(a.asset_code, ''),
	CASE WHEN w.site <> '' THEN w.site ELSE COALESCE(a.site, '') END,
	CASE WHEN w.client_name <> '' THEN w.client_name ELSE COALESCE(a.client_name, 'SIGNA') END,
	CASE WHEN w.modality <> '' THEN w.modality ELSE COALESCE(a.modality, 'CT') END,
	CASE WHEN w.manufacturer <> '' THEN w.manufacturer ELSE COALESCE(a.manufacturer, '') END,
	CASE WHEN w.model <> '' THEN w.model ELSE COALESCE(a.model, '') END,
	CASE WHEN w.serial_number <> '' THEN w.serial_number ELSE COALESCE(a.serial_number, '') END,
	w.origin, COALESCE(w.source_incident_id, ''), COALESCE(w.source_file, ''), COALESCE(w.source_sha256, ''),
	COALESCE(w.source_log_ref, ''), w.title, w.description, COALESCE(w.fault_code, ''),
	w.priority, w.operational_status, w.status,
	w.primary_assignee_id, COALESCE(up.full_name, ''),
	w.backup_assignee_id, COALESCE(ub.full_name, ''),
	w.external_assignee_id, COALESCE(ue.full_name, ''),
	COALESCE(w.next_action, ''), w.due_at, w.version, w.idempotency_key,
	w.created_by, COALESCE(uc.full_name, ''),
	(SELECT COUNT(*) FROM interventions iv WHERE iv.work_order_id = w.id),
	(SELECT COUNT(*) FROM attachments at WHERE at.work_order_id = w.id),
	w.created_at, w.updated_at, w.closed_at
`

const workOrderFromJoins = `
	FROM work_orders w
	LEFT JOIN assets a ON a.id = w.asset_id
	LEFT JOIN users up ON up.id = w.primary_assignee_id
	LEFT JOIN users ub ON ub.id = w.backup_assignee_id
	LEFT JOIN users ue ON ue.id = w.external_assignee_id
	LEFT JOIN users uc ON uc.id = w.created_by
`

func scanWorkOrder(row interface {
	Scan(dest ...interface{}) error
}) (*models.WorkOrder, error) {
	var wo models.WorkOrder
	var assetID, primaryID, backupID, extID, createdBy sql.NullInt64
	var dueAt, closedAt sql.NullTime
	var idemp sql.NullString
	err := row.Scan(
		&wo.ID, &wo.Code, &assetID, &wo.AssetCode,
		&wo.Site, &wo.ClientName, &wo.Modality, &wo.Manufacturer, &wo.Model, &wo.SerialNumber,
		&wo.Origin, &wo.SourceIncidentID, &wo.SourceFile, &wo.SourceSHA256,
		&wo.SourceLogRef, &wo.Title, &wo.Description, &wo.FaultCode,
		&wo.Priority, &wo.OperationalStatus, &wo.Status,
		&primaryID, &wo.PrimaryAssigneeName,
		&backupID, &wo.BackupAssigneeName,
		&extID, &wo.ExternalAssigneeName,
		&wo.NextAction, &dueAt, &wo.Version, &idemp,
		&createdBy, &wo.CreatedByName,
		&wo.InterventionsCount, &wo.AttachmentsCount,
		&wo.CreatedAt, &wo.UpdatedAt, &closedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if assetID.Valid {
		wo.AssetID = assetID.Int64
	}
	if primaryID.Valid {
		v := primaryID.Int64
		wo.PrimaryAssigneeID = &v
	}
	if backupID.Valid {
		v := backupID.Int64
		wo.BackupAssigneeID = &v
	}
	if extID.Valid {
		v := extID.Int64
		wo.ExternalAssigneeID = &v
	}
	if createdBy.Valid {
		v := createdBy.Int64
		wo.CreatedBy = &v
	}
	if dueAt.Valid {
		t := dueAt.Time.UTC()
		wo.DueAt = &t
	}
	if closedAt.Valid {
		t := closedAt.Time.UTC()
		wo.ClosedAt = &t
	}
	if idemp.Valid {
		wo.IdempotencyKey = idemp.String
	}
	wo.CreatedAt = wo.CreatedAt.UTC()
	wo.UpdatedAt = wo.UpdatedAt.UTC()
	wo.IsOverdue = wo.Status != "cerrada" && wo.DueAt != nil && wo.DueAt.Before(time.Now().UTC())
	return &wo, nil
}

func (r *PostgresFieldServiceRepository) CreateWorkOrder(wo *models.WorkOrder) (*models.WorkOrder, error) {
	if wo.IdempotencyKey != "" {
		if existing, err := r.GetWorkOrderByIdempotencyKey(wo.IdempotencyKey); err == nil {
			return existing, ErrDuplicate
		}
	}
	now := time.Now().UTC()
	code := wo.Code
	if code == "" {
		code = fmt.Sprintf("OT-%d-%s", now.Year(), strings.ToUpper(GenerateSecureID("")[:6]))
	}
	origin := wo.Origin
	if origin == "" {
		origin = "manual"
	}
	priority := wo.Priority
	if priority == "" {
		priority = "P3"
	}
	opStatus := wo.OperationalStatus
	if opStatus == "" {
		opStatus = "DEGRADED"
	}
	status := wo.Status
	if status == "" {
		if wo.PrimaryAssigneeID != nil {
			status = "asignada"
		} else {
			status = "recibida"
		}
	}
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO work_orders (
			code, asset_id, site, client_name, modality, manufacturer, model, serial_number,
			origin, source_incident_id, source_file, source_sha256, source_log_ref,
			title, description, fault_code, priority, operational_status, status,
			primary_assignee_id, backup_assignee_id, external_assignee_id,
			next_action, due_at, version, idempotency_key, created_by, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,1,$25,$26,$27,$27)
		RETURNING id
	`, code, sqlNullInt64(wo.AssetID), wo.Site, wo.ClientName, wo.Modality, wo.Manufacturer, wo.Model, wo.SerialNumber,
		origin, wo.SourceIncidentID, wo.SourceFile, wo.SourceSHA256, wo.SourceLogRef,
		wo.Title, wo.Description, wo.FaultCode, priority, opStatus, status,
		wo.PrimaryAssigneeID, wo.BackupAssigneeID, wo.ExternalAssigneeID,
		wo.NextAction, wo.DueAt, sqlNullStr(wo.IdempotencyKey), wo.CreatedBy, now).Scan(&id)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "idempotency_key") && wo.IdempotencyKey != "" {
			if existing, err2 := r.GetWorkOrderByIdempotencyKey(wo.IdempotencyKey); err2 == nil {
				return existing, ErrDuplicate
			}
		}
		return nil, err
	}
	return r.GetWorkOrderByID(id)
}

func (r *PostgresFieldServiceRepository) GetWorkOrderByID(id int64) (*models.WorkOrder, error) {
	return scanWorkOrder(r.db.QueryRow(`SELECT `+workOrderSelectCols+workOrderFromJoins+` WHERE w.id = $1`, id))
}

func (r *PostgresFieldServiceRepository) GetWorkOrderByIdempotencyKey(key string) (*models.WorkOrder, error) {
	k := strings.TrimSpace(key)
	if k == "" {
		return nil, ErrNotFound
	}
	return scanWorkOrder(r.db.QueryRow(`SELECT `+workOrderSelectCols+workOrderFromJoins+` WHERE w.idempotency_key = $1`, k))
}

func (r *PostgresFieldServiceRepository) ListWorkOrders(filter WorkOrderFilter) ([]models.WorkOrder, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if filter.RestrictExternalUID != nil {
		where = append(where, fmt.Sprintf("(w.external_assignee_id = $%d OR w.primary_assignee_id = $%d)", idx, idx))
		args = append(args, *filter.RestrictExternalUID)
		idx++
	}
	if o := strings.ToLower(strings.TrimSpace(filter.Origin)); o != "" {
		if o == "telemetry" {
			where = append(where, "LOWER(w.origin) LIKE 'telemetry%'")
		} else {
			where = append(where, fmt.Sprintf("LOWER(w.origin) = $%d", idx))
			args = append(args, o)
			idx++
		}
	}
	if p := strings.ToUpper(strings.TrimSpace(filter.Priority)); p != "" {
		where = append(where, fmt.Sprintf("UPPER(w.priority) = $%d", idx))
		args = append(args, p)
		idx++
	}
	if s := strings.ToLower(strings.TrimSpace(filter.Status)); s != "" {
		where = append(where, fmt.Sprintf("LOWER(w.status) = $%d", idx))
		args = append(args, s)
		idx++
	}
	if m := strings.ToUpper(strings.TrimSpace(filter.Modality)); m != "" {
		where = append(where, fmt.Sprintf("UPPER(CASE WHEN w.modality <> '' THEN w.modality ELSE COALESCE(a.modality, '') END) = $%d", idx))
		args = append(args, m)
		idx++
	}
	if filter.AssetID != nil {
		where = append(where, fmt.Sprintf("w.asset_id = $%d", idx))
		args = append(args, *filter.AssetID)
		idx++
	}
	if filter.MineUserID != nil {
		where = append(where, fmt.Sprintf("(w.primary_assignee_id = $%d OR w.backup_assignee_id = $%d OR w.external_assignee_id = $%d)", idx, idx, idx))
		args = append(args, *filter.MineUserID)
		idx++
	}
	if filter.OnlyCritical {
		where = append(where, "UPPER(w.priority) = 'P1' AND LOWER(w.status) <> 'cerrada'")
	}
	if filter.OnlyOverdue {
		where = append(where, "LOWER(w.status) <> 'cerrada' AND w.due_at IS NOT NULL AND w.due_at < (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')")
	}
	if filter.OnlyPendingConsult {
		where = append(where, "LOWER(w.status) IN ('en_revision', 'pendiente_decision')")
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		where = append(where, fmt.Sprintf(`(
			LOWER(w.code) LIKE $%d OR LOWER(w.title) LIKE $%d OR LOWER(w.description) LIKE $%d OR
			LOWER(w.fault_code) LIKE $%d OR LOWER(w.site) LIKE $%d OR LOWER(w.manufacturer) LIKE $%d OR
			LOWER(w.model) LIKE $%d OR LOWER(w.serial_number) LIKE $%d OR LOWER(COALESCE(a.asset_code, '')) LIKE $%d
		)`, idx, idx, idx, idx, idx, idx, idx, idx, idx))
		args = append(args, like)
		idx++
	}

	query := `SELECT ` + workOrderSelectCols + workOrderFromJoins + ` WHERE ` + strings.Join(where, " AND ") + ` ORDER BY w.created_at DESC, w.id DESC`
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.WorkOrder{}
	for rows.Next() {
		wo, err := scanWorkOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *wo)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) UpdateWorkOrder(id int64, expectedVersion int, patch *models.WorkOrder) (*models.WorkOrder, error) {
	existing, err := r.GetWorkOrderByID(id)
	if err != nil {
		return nil, err
	}
	if expectedVersion > 0 && existing.Version != expectedVersion {
		return nil, fmt.Errorf("%w: versión esperada %d, versión actual %d", ErrVersionConflict, expectedVersion, existing.Version)
	}
	if strings.TrimSpace(patch.Title) != "" {
		existing.Title = strings.TrimSpace(patch.Title)
	}
	if patch.Description != "" {
		existing.Description = patch.Description
	}
	if patch.FaultCode != "" {
		existing.FaultCode = patch.FaultCode
	}
	if strings.TrimSpace(patch.Priority) != "" {
		existing.Priority = strings.ToUpper(strings.TrimSpace(patch.Priority))
	}
	if strings.TrimSpace(patch.OperationalStatus) != "" {
		existing.OperationalStatus = strings.ToUpper(strings.TrimSpace(patch.OperationalStatus))
	}
	if strings.TrimSpace(patch.Status) != "" {
		existing.Status = strings.ToLower(strings.TrimSpace(patch.Status))
		if existing.Status == "cerrada" {
			now := time.Now().UTC()
			existing.ClosedAt = &now
		}
	}
	if patch.PrimaryAssigneeID != nil {
		if *patch.PrimaryAssigneeID <= 0 {
			existing.PrimaryAssigneeID = nil
		} else {
			v := *patch.PrimaryAssigneeID
			existing.PrimaryAssigneeID = &v
		}
	}
	if patch.BackupAssigneeID != nil {
		if *patch.BackupAssigneeID <= 0 {
			existing.BackupAssigneeID = nil
		} else {
			v := *patch.BackupAssigneeID
			existing.BackupAssigneeID = &v
		}
	}
	if patch.ExternalAssigneeID != nil {
		if *patch.ExternalAssigneeID <= 0 {
			existing.ExternalAssigneeID = nil
		} else {
			v := *patch.ExternalAssigneeID
			existing.ExternalAssigneeID = &v
		}
	}
	if patch.NextAction != "" {
		existing.NextAction = patch.NextAction
	}
	if patch.DueAt != nil {
		t := patch.DueAt.UTC()
		existing.DueAt = &t
	}
	now := time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE work_orders
		SET title = $1, description = $2, fault_code = $3, priority = $4, operational_status = $5,
		    status = $6, primary_assignee_id = $7, backup_assignee_id = $8, external_assignee_id = $9,
		    next_action = $10, due_at = $11, closed_at = $12, version = version + 1, updated_at = $13
		WHERE id = $14 AND version = $15
	`, existing.Title, existing.Description, existing.FaultCode, existing.Priority, existing.OperationalStatus,
		existing.Status, existing.PrimaryAssigneeID, existing.BackupAssigneeID, existing.ExternalAssigneeID,
		existing.NextAction, existing.DueAt, existing.ClosedAt, now, id, existing.Version)
	if err != nil {
		return nil, err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, ErrVersionConflict
	}
	return r.GetWorkOrderByID(id)
}

func (r *PostgresFieldServiceRepository) IsExternalUserAssignedToWorkOrder(workOrderID int64, userID int64) (bool, error) {
	var assigned bool
	err := r.db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM work_orders WHERE id = $1 AND (external_assignee_id = $2 OR primary_assignee_id = $2))
	`, workOrderID, userID).Scan(&assigned)
	return assigned, err
}

func scanIntervention(row interface {
	Scan(dest ...interface{}) error
}) (*models.Intervention, error) {
	var iv models.Intervention
	var nextDue sql.NullTime
	var idemp sql.NullString
	err := row.Scan(
		&iv.ID, &iv.WorkOrderID, &iv.WorkOrderCode, &iv.AuthorID, &iv.AuthorName, &iv.AuthorRole,
		&iv.Type, &iv.Description, &iv.Result, &iv.NextAction, &nextDue, &iv.EvidenceJustification, &idemp, &iv.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if nextDue.Valid {
		t := nextDue.Time.UTC()
		iv.NextDueAt = &t
	}
	if idemp.Valid {
		iv.IdempotencyKey = idemp.String
	}
	iv.CreatedAt = iv.CreatedAt.UTC()
	return &iv, nil
}

func (r *PostgresFieldServiceRepository) attachInterventionFiles(iv *models.Intervention) {
	if iv == nil {
		return
	}
	ivID := iv.ID
	atts, err := r.ListAttachments(AttachmentFilter{InterventionID: &ivID})
	if err == nil {
		iv.Attachments = atts
	}
}

func (r *PostgresFieldServiceRepository) GetInterventionByIdempotencyKey(key string) (*models.Intervention, error) {
	k := strings.TrimSpace(key)
	if k == "" {
		return nil, ErrNotFound
	}
	iv, err := scanIntervention(r.db.QueryRow(`
		SELECT i.id, i.work_order_id, COALESCE(w.code, ''), i.author_id, COALESCE(u.full_name, ''), COALESCE(u.role, ''),
		       i.type, i.description, COALESCE(i.result, ''), COALESCE(i.next_action, ''), i.next_due_at,
		       COALESCE(i.evidence_justification, ''), i.idempotency_key, i.created_at
		FROM interventions i
		LEFT JOIN work_orders w ON w.id = i.work_order_id
		LEFT JOIN users u ON u.id = i.author_id
		WHERE i.idempotency_key = $1
	`, k))
	if err != nil {
		return nil, err
	}
	r.attachInterventionFiles(iv)
	return iv, nil
}

func (r *PostgresFieldServiceRepository) CreateIntervention(iv *models.Intervention, newTicketStatus string, attachmentIDs []string) (*models.Intervention, *models.WorkOrder, error) {
	if key := strings.TrimSpace(iv.IdempotencyKey); key != "" {
		if existing, err := r.GetInterventionByIdempotencyKey(key); err == nil {
			wo, _ := r.GetWorkOrderByID(existing.WorkOrderID)
			return existing, wo, ErrDuplicate
		}
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	var id int64
	err = tx.QueryRow(`
		INSERT INTO interventions (work_order_id, author_id, type, description, result, next_action, next_due_at, evidence_justification, idempotency_key, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id
	`, iv.WorkOrderID, iv.AuthorID, iv.Type, iv.Description, iv.Result, iv.NextAction, iv.NextDueAt, iv.EvidenceJustification, sqlNullStr(iv.IdempotencyKey), now).Scan(&id)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "idempotency_key") && iv.IdempotencyKey != "" {
			if existing, err2 := r.GetInterventionByIdempotencyKey(iv.IdempotencyKey); err2 == nil {
				wo, _ := r.GetWorkOrderByID(existing.WorkOrderID)
				return existing, wo, ErrDuplicate
			}
		}
		return nil, nil, err
	}

	for _, attID := range attachmentIDs {
		_, err = tx.Exec(`
			UPDATE attachments
			SET intervention_id = $1,
			    work_order_id = COALESCE(work_order_id, $2)
			WHERE id = $3
		`, id, iv.WorkOrderID, attID)
		if err != nil {
			return nil, nil, err
		}
	}

	_, err = tx.Exec(`
		UPDATE work_orders
		SET next_action = CASE WHEN $1 <> '' THEN $1 ELSE next_action END,
		    due_at = COALESCE($2, due_at),
		    status = CASE WHEN $3 <> '' THEN $3 ELSE status END,
		    version = version + 1,
		    updated_at = $4
		WHERE id = $5
	`, strings.TrimSpace(iv.NextAction), iv.NextDueAt, strings.ToLower(strings.TrimSpace(newTicketStatus)), now, iv.WorkOrderID)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	createdIv, err := scanIntervention(r.db.QueryRow(`
		SELECT i.id, i.work_order_id, COALESCE(w.code, ''), i.author_id, COALESCE(u.full_name, ''), COALESCE(u.role, ''),
		       i.type, i.description, COALESCE(i.result, ''), COALESCE(i.next_action, ''), i.next_due_at,
		       COALESCE(i.evidence_justification, ''), i.idempotency_key, i.created_at
		FROM interventions i
		LEFT JOIN work_orders w ON w.id = i.work_order_id
		LEFT JOIN users u ON u.id = i.author_id
		WHERE i.id = $1
	`, id))
	if err != nil {
		return nil, nil, err
	}
	r.attachInterventionFiles(createdIv)
	updatedWO, err := r.GetWorkOrderByID(iv.WorkOrderID)
	if err != nil {
		return nil, nil, err
	}
	return createdIv, updatedWO, nil
}

func (r *PostgresFieldServiceRepository) ListInterventionsByWorkOrder(workOrderID int64) ([]models.Intervention, error) {
	rows, err := r.db.Query(`
		SELECT i.id, i.work_order_id, COALESCE(w.code, ''), i.author_id, COALESCE(u.full_name, ''), COALESCE(u.role, ''),
		       i.type, i.description, COALESCE(i.result, ''), COALESCE(i.next_action, ''), i.next_due_at,
		       COALESCE(i.evidence_justification, ''), i.idempotency_key, i.created_at
		FROM interventions i
		LEFT JOIN work_orders w ON w.id = i.work_order_id
		LEFT JOIN users u ON u.id = i.author_id
		WHERE i.work_order_id = $1
		ORDER BY i.created_at DESC, i.id DESC
	`, workOrderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Intervention{}
	for rows.Next() {
		iv, err := scanIntervention(rows)
		if err != nil {
			return nil, err
		}
		r.attachInterventionFiles(iv)
		out = append(out, *iv)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) ListRecentInterventions(restrictExternalUID *int64, limit int) ([]models.Intervention, error) {
	if limit <= 0 || limit > 200 {
		limit = 30
	}
	var rows *sql.Rows
	var err error
	if restrictExternalUID != nil {
		rows, err = r.db.Query(`
			SELECT i.id, i.work_order_id, COALESCE(w.code, ''), i.author_id, COALESCE(u.full_name, ''), COALESCE(u.role, ''),
			       i.type, i.description, COALESCE(i.result, ''), COALESCE(i.next_action, ''), i.next_due_at,
			       COALESCE(i.evidence_justification, ''), i.idempotency_key, i.created_at
			FROM interventions i
			INNER JOIN work_orders w ON w.id = i.work_order_id
			LEFT JOIN users u ON u.id = i.author_id
			WHERE w.external_assignee_id = $1 OR w.primary_assignee_id = $1
			ORDER BY i.created_at DESC, i.id DESC
			LIMIT $2
		`, *restrictExternalUID, limit)
	} else {
		rows, err = r.db.Query(`
			SELECT i.id, i.work_order_id, COALESCE(w.code, ''), i.author_id, COALESCE(u.full_name, ''), COALESCE(u.role, ''),
			       i.type, i.description, COALESCE(i.result, ''), COALESCE(i.next_action, ''), i.next_due_at,
			       COALESCE(i.evidence_justification, ''), i.idempotency_key, i.created_at
			FROM interventions i
			LEFT JOIN work_orders w ON w.id = i.work_order_id
			LEFT JOIN users u ON u.id = i.author_id
			ORDER BY i.created_at DESC, i.id DESC
			LIMIT $1
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Intervention{}
	for rows.Next() {
		iv, err := scanIntervention(rows)
		if err != nil {
			return nil, err
		}
		r.attachInterventionFiles(iv)
		out = append(out, *iv)
	}
	return out, nil
}

func scanAttachment(row interface {
	Scan(dest ...interface{}) error
}) (*models.Attachment, error) {
	var a models.Attachment
	var woID, intID, assetID sql.NullInt64
	var uploaderName sql.NullString
	err := row.Scan(
		&a.ID, &woID, &intID, &assetID, &a.OriginalName, &a.SafeFilename, &a.MimeType,
		&a.SizeBytes, &a.SHA256, &a.StorageKey, &a.UploadedBy, &uploaderName, &a.SharedWithExternal, &a.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if woID.Valid {
		v := woID.Int64
		a.WorkOrderID = &v
	}
	if intID.Valid {
		v := intID.Int64
		a.InterventionID = &v
	}
	if assetID.Valid {
		v := assetID.Int64
		a.AssetID = &v
	}
	if uploaderName.Valid {
		a.UploadedByName = uploaderName.String
	}
	a.CreatedAt = a.CreatedAt.UTC()
	return &a, nil
}

func (r *PostgresFieldServiceRepository) CreateAttachment(att *models.Attachment) (*models.Attachment, error) {
	now := att.CreatedAt.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	_, err := r.db.Exec(`
		INSERT INTO attachments (id, work_order_id, intervention_id, asset_id, original_name, safe_filename, mime_type, size_bytes, sha256, storage_key, uploaded_by, shared_with_external, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`, att.ID, att.WorkOrderID, att.InterventionID, att.AssetID, att.OriginalName, att.SafeFilename,
		att.MimeType, att.SizeBytes, att.SHA256, att.StorageKey, att.UploadedBy, att.SharedWithExternal, now)
	if err != nil {
		return nil, err
	}
	return r.GetAttachmentByID(att.ID)
}

func (r *PostgresFieldServiceRepository) GetAttachmentByID(id string) (*models.Attachment, error) {
	row := r.db.QueryRow(`
		SELECT a.id, a.work_order_id, a.intervention_id, a.asset_id, a.original_name, a.safe_filename,
		       a.mime_type, a.size_bytes, a.sha256, a.storage_key, a.uploaded_by, u.full_name,
		       a.shared_with_external, a.created_at
		FROM attachments a
		LEFT JOIN users u ON u.id = a.uploaded_by
		WHERE a.id = $1
	`, id)
	return scanAttachment(row)
}

func (r *PostgresFieldServiceRepository) ListAttachments(filter AttachmentFilter) ([]models.Attachment, error) {
	conds := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1

	if filter.WorkOrderID != nil {
		conds = append(conds, fmt.Sprintf("a.work_order_id = $%d", argIdx))
		args = append(args, *filter.WorkOrderID)
		argIdx++
	}
	if filter.InterventionID != nil {
		conds = append(conds, fmt.Sprintf("a.intervention_id = $%d", argIdx))
		args = append(args, *filter.InterventionID)
		argIdx++
	}
	if filter.AssetID != nil {
		conds = append(conds, fmt.Sprintf("a.asset_id = $%d", argIdx))
		args = append(args, *filter.AssetID)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT a.id, a.work_order_id, a.intervention_id, a.asset_id, a.original_name, a.safe_filename,
		       a.mime_type, a.size_bytes, a.sha256, a.storage_key, a.uploaded_by, u.full_name,
		       a.shared_with_external, a.created_at
		FROM attachments a
		LEFT JOIN users u ON u.id = a.uploaded_by
		WHERE %s
		ORDER BY a.created_at DESC
	`, strings.Join(conds, " AND "))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Attachment{}
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) SetAttachmentExternalSharing(id string, shared bool) (*models.Attachment, error) {
	res, err := r.db.Exec(`UPDATE attachments SET shared_with_external = $1 WHERE id = $2`, shared, id)
	if err != nil {
		return nil, err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, ErrNotFound
	}
	return r.GetAttachmentByID(id)
}

func (r *PostgresFieldServiceRepository) RecordAuditEvent(ev *models.AuditEvent) error {
	payload := "{}"
	if ev.Changes != nil {
		if b, err := json.Marshal(ev.Changes); err == nil {
			payload = string(b)
		}
	}
	_, err := r.db.Exec(`
		INSERT INTO audit_events (actor_user_id, actor_username, actor_role, entity_type, entity_id, action, changes_json, ip_address, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9)
	`, ev.ActorUserID, ev.ActorUsername, ev.ActorRole, ev.EntityType, ev.EntityID, ev.Action, payload, ev.IPAddress, time.Now().UTC())
	return err
}

func (r *PostgresFieldServiceRepository) ListAuditEvents(filter AuditFilter) ([]models.AuditEvent, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	conds := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1
	if filter.EntityType != "" {
		conds = append(conds, fmt.Sprintf("LOWER(entity_type) = LOWER($%d)", argIdx))
		args = append(args, filter.EntityType)
		argIdx++
	}
	if filter.EntityID != "" {
		conds = append(conds, fmt.Sprintf("entity_id = $%d", argIdx))
		args = append(args, filter.EntityID)
		argIdx++
	}
	if filter.Action != "" {
		conds = append(conds, fmt.Sprintf("LOWER(action) = LOWER($%d)", argIdx))
		args = append(args, filter.Action)
		argIdx++
	}
	args = append(args, limit)

	query := fmt.Sprintf(`
		SELECT id, actor_user_id, actor_username, actor_role, entity_type, entity_id, action, changes_json, ip_address, created_at
		FROM audit_events
		WHERE %s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d
	`, strings.Join(conds, " AND "), argIdx)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.AuditEvent{}
	for rows.Next() {
		var ev models.AuditEvent
		var actorID sql.NullInt64
		var rawJSON []byte
		if err := rows.Scan(&ev.ID, &actorID, &ev.ActorUsername, &ev.ActorRole, &ev.EntityType, &ev.EntityID, &ev.Action, &rawJSON, &ev.IPAddress, &ev.CreatedAt); err != nil {
			return nil, err
		}
		if actorID.Valid {
			v := actorID.Int64
			ev.ActorUserID = &v
		}
		if len(rawJSON) > 0 {
			_ = json.Unmarshal(rawJSON, &ev.Changes)
		}
		ev.CreatedAt = ev.CreatedAt.UTC()
		out = append(out, ev)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) HasVerificationIntervention(workOrderID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM interventions WHERE work_order_id = $1 AND LOWER(type) = 'verificacion')
	`, workOrderID).Scan(&exists)
	return exists, err
}

const assignmentSelectCols = `
	a.id, a.work_order_id, a.action_type,
	a.from_primary_id, COALESCE(uf.full_name, ''),
	a.to_primary_id, COALESCE(ut.full_name, ''),
	a.backup_assignee_id, COALESCE(ub.full_name, ''),
	a.requested_by, COALESCE(ur.full_name, ''),
	a.status, COALESCE(a.handoff_notes, ''), COALESCE(a.pending_tools, ''),
	COALESCE(a.equipment_conditions, ''), COALESCE(a.safety_restrictions, ''),
	COALESCE(a.response_notes, ''), a.responded_by, COALESCE(ures.full_name, ''),
	a.responded_at, a.created_at
`

const assignmentFromJoins = `
	FROM work_order_assignments a
	LEFT JOIN users uf ON uf.id = a.from_primary_id
	LEFT JOIN users ut ON ut.id = a.to_primary_id
	LEFT JOIN users ub ON ub.id = a.backup_assignee_id
	LEFT JOIN users ur ON ur.id = a.requested_by
	LEFT JOIN users ures ON ures.id = a.responded_by
`

func scanAssignment(row interface {
	Scan(dest ...interface{}) error
}) (*models.WorkOrderAssignment, error) {
	var a models.WorkOrderAssignment
	var fromID, backupID, respBy sql.NullInt64
	var respAt sql.NullTime
	err := row.Scan(
		&a.ID, &a.WorkOrderID, &a.ActionType,
		&fromID, &a.FromPrimaryName,
		&a.ToPrimaryID, &a.ToPrimaryName,
		&backupID, &a.BackupAssigneeName,
		&a.RequestedBy, &a.RequestedByName,
		&a.Status, &a.HandoffNotes, &a.PendingTools,
		&a.EquipmentConditions, &a.SafetyRestrictions,
		&a.ResponseNotes, &respBy, &a.RespondedByName,
		&respAt, &a.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if fromID.Valid {
		v := fromID.Int64
		a.FromPrimaryID = &v
	}
	if backupID.Valid {
		v := backupID.Int64
		a.BackupAssigneeID = &v
	}
	if respBy.Valid {
		v := respBy.Int64
		a.RespondedBy = &v
	}
	if respAt.Valid {
		t := respAt.Time.UTC()
		a.RespondedAt = &t
	}
	a.CreatedAt = a.CreatedAt.UTC()
	return &a, nil
}

func (r *PostgresFieldServiceRepository) CreateAssignment(a *models.WorkOrderAssignment) (*models.WorkOrderAssignment, error) {
	now := time.Now().UTC()
	status := a.Status
	if status == "" {
		status = "pending"
	}
	actionType := a.ActionType
	if actionType == "" {
		actionType = "handoff"
	}
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO work_order_assignments (
			work_order_id, action_type, from_primary_id, to_primary_id, backup_assignee_id,
			requested_by, status, handoff_notes, pending_tools, equipment_conditions,
			safety_restrictions, response_notes, responded_by, responded_at, created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING id
	`, a.WorkOrderID, actionType, a.FromPrimaryID, a.ToPrimaryID, a.BackupAssigneeID,
		a.RequestedBy, status, a.HandoffNotes, a.PendingTools, a.EquipmentConditions,
		a.SafetyRestrictions, a.ResponseNotes, a.RespondedBy, a.RespondedAt, now).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetAssignmentByID(id)
}

func (r *PostgresFieldServiceRepository) GetAssignmentByID(id int64) (*models.WorkOrderAssignment, error) {
	return scanAssignment(r.db.QueryRow(`SELECT `+assignmentSelectCols+assignmentFromJoins+` WHERE a.id = $1`, id))
}

func (r *PostgresFieldServiceRepository) GetPendingHandoffByWorkOrder(workOrderID int64) (*models.WorkOrderAssignment, error) {
	return scanAssignment(r.db.QueryRow(`SELECT `+assignmentSelectCols+assignmentFromJoins+` WHERE a.work_order_id = $1 AND a.status = 'pending' ORDER BY a.id DESC LIMIT 1`, workOrderID))
}

func (r *PostgresFieldServiceRepository) ListAssignmentsByWorkOrder(workOrderID int64) ([]models.WorkOrderAssignment, error) {
	rows, err := r.db.Query(`SELECT `+assignmentSelectCols+assignmentFromJoins+` WHERE a.work_order_id = $1 ORDER BY a.id DESC`, workOrderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.WorkOrderAssignment{}
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) ResolveAssignment(id int64, status string, respondedBy int64, responseNotes string, applyToWorkOrder bool, expectedWOVersion int) (*models.WorkOrderAssignment, *models.WorkOrder, error) {
	a, err := r.GetAssignmentByID(id)
	if err != nil {
		return nil, nil, err
	}
	wo, err := r.GetWorkOrderByID(a.WorkOrderID)
	if err != nil {
		return nil, nil, err
	}
	if expectedWOVersion > 0 && wo.Version != expectedWOVersion {
		return nil, nil, fmt.Errorf("%w: versión esperada %d, versión actual %d", ErrVersionConflict, expectedWOVersion, wo.Version)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	_, err = tx.Exec(`
		UPDATE work_order_assignments
		SET status = $1, response_notes = $2, responded_by = $3, responded_at = $4
		WHERE id = $5
	`, status, strings.TrimSpace(responseNotes), respondedBy, now, id)
	if err != nil {
		return nil, nil, err
	}

	if applyToWorkOrder {
		var nextBackup *int64 = wo.BackupAssigneeID
		if a.BackupAssigneeID != nil && *a.BackupAssigneeID > 0 {
			b := *a.BackupAssigneeID
			nextBackup = &b
		} else if nextBackup != nil && *nextBackup == a.ToPrimaryID {
			if a.FromPrimaryID != nil && *a.FromPrimaryID != a.ToPrimaryID {
				prev := *a.FromPrimaryID
				nextBackup = &prev
			} else {
				nextBackup = nil
			}
		}
		nextStatus := wo.Status
		if nextStatus == "recibida" {
			nextStatus = "asignada"
		}
		res, err := tx.Exec(`
			UPDATE work_orders
			SET primary_assignee_id = $1, backup_assignee_id = $2, status = $3, version = version + 1, updated_at = $4
			WHERE id = $5 AND version = $6
		`, a.ToPrimaryID, nextBackup, nextStatus, now, wo.ID, wo.Version)
		if err != nil {
			return nil, nil, err
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			return nil, nil, ErrVersionConflict
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	updatedA, err := r.GetAssignmentByID(id)
	if err != nil {
		return nil, nil, err
	}
	updatedWO, err := r.GetWorkOrderByID(wo.ID)
	if err != nil {
		return nil, nil, err
	}
	return updatedA, updatedWO, nil
}

func (r *PostgresFieldServiceRepository) FindFirstUserByRole(role models.UserRole) (*models.User, error) {
	return scanUser(r.db.QueryRow(`
		SELECT id, username, email, full_name, role, organization, password_hash, is_active, created_at, updated_at
		FROM users
		WHERE LOWER(role) = LOWER($1) AND is_active = true
		ORDER BY id ASC
		LIMIT 1
	`, string(role)))
}

func (r *PostgresFieldServiceRepository) ListEscalationPolicies() ([]models.EscalationPolicy, error) {
	rows, err := r.db.Query(`
		SELECT priority, response_minutes, escalation_minutes, auto_escalate_ge_philips, updated_at
		FROM escalation_policies
		ORDER BY priority ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.EscalationPolicy{}
	for rows.Next() {
		var p models.EscalationPolicy
		if err := rows.Scan(&p.Priority, &p.ResponseMinutes, &p.EscalationMinutes, &p.AutoEscalateGEPhilips, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.UpdatedAt = p.UpdatedAt.UTC()
		out = append(out, p)
	}
	if len(out) == 0 {
		return models.DefaultEscalationPolicies(), nil
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) UpsertEscalationPolicy(p models.EscalationPolicy) (*models.EscalationPolicy, error) {
	pr := strings.ToUpper(strings.TrimSpace(p.Priority))
	now := time.Now().UTC()
	_, err := r.db.Exec(`
		INSERT INTO escalation_policies (priority, response_minutes, escalation_minutes, auto_escalate_ge_philips, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (priority) DO UPDATE
		SET response_minutes = EXCLUDED.response_minutes,
		    escalation_minutes = EXCLUDED.escalation_minutes,
		    auto_escalate_ge_philips = EXCLUDED.auto_escalate_ge_philips,
		    updated_at = EXCLUDED.updated_at
	`, pr, p.ResponseMinutes, p.EscalationMinutes, p.AutoEscalateGEPhilips, now)
	if err != nil {
		return nil, err
	}
	cp := p
	cp.Priority = pr
	cp.UpdatedAt = now
	return &cp, nil
}

const escalationSelectCols = `
	e.id, e.work_order_id, COALESCE(w.code, ''), COALESCE(w.title, ''), COALESCE(w.priority, ''),
	e.level, e.trigger_type, e.target_user_id, COALESCE(ut.full_name, ''), COALESCE(ut.role, ''),
	e.requested_by, COALESCE(ur.full_name, ''), e.reason, COALESCE(e.previous_tests_summary, ''),
	COALESCE(e.question, ''), e.shared_attachment_ids, e.status, COALESCE(e.response_text, ''),
	e.responded_by, COALESCE(ures.full_name, ''), e.responded_at, e.acknowledged_at,
	COALESCE(e.suspension_reason, ''), e.alert_dedup_key, e.created_at, e.updated_at
`

const escalationFromJoins = `
	FROM work_order_escalations e
	LEFT JOIN work_orders w ON w.id = e.work_order_id
	LEFT JOIN users ut ON ut.id = e.target_user_id
	LEFT JOIN users ur ON ur.id = e.requested_by
	LEFT JOIN users ures ON ures.id = e.responded_by
`

func scanEscalation(row interface {
	Scan(dest ...interface{}) error
}) (*models.WorkOrderEscalation, error) {
	var e models.WorkOrderEscalation
	var sharedJSON []byte
	var respBy sql.NullInt64
	var respAt, ackAt sql.NullTime
	var dedup sql.NullString
	err := row.Scan(
		&e.ID, &e.WorkOrderID, &e.WorkOrderCode, &e.WorkOrderTitle, &e.WorkOrderPriority,
		&e.Level, &e.TriggerType, &e.TargetUserID, &e.TargetUserName, &e.TargetUserRole,
		&e.RequestedBy, &e.RequestedByName, &e.Reason, &e.PreviousTestsSummary,
		&e.Question, &sharedJSON, &e.Status, &e.ResponseText,
		&respBy, &e.RespondedByName, &respAt, &ackAt,
		&e.SuspensionReason, &dedup, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(sharedJSON) > 0 {
		_ = json.Unmarshal(sharedJSON, &e.SharedAttachmentIDs)
	}
	if respBy.Valid {
		v := respBy.Int64
		e.RespondedBy = &v
	}
	if respAt.Valid {
		t := respAt.Time.UTC()
		e.RespondedAt = &t
	}
	if ackAt.Valid {
		t := ackAt.Time.UTC()
		e.AcknowledgedAt = &t
	}
	if dedup.Valid {
		e.AlertDedupKey = dedup.String
	}
	e.CreatedAt = e.CreatedAt.UTC()
	e.UpdatedAt = e.UpdatedAt.UTC()
	return &e, nil
}

func (r *PostgresFieldServiceRepository) CreateEscalation(e *models.WorkOrderEscalation, setExternalAssignee bool, shareAttachmentIDs []string, moveToEscalated bool) (*models.WorkOrderEscalation, *models.WorkOrder, error) {
	wo, err := r.GetWorkOrderByID(e.WorkOrderID)
	if err != nil {
		return nil, nil, err
	}
	if key := strings.TrimSpace(e.AlertDedupKey); key != "" {
		if existing, err := scanEscalation(r.db.QueryRow(`SELECT `+escalationSelectCols+escalationFromJoins+` WHERE e.alert_dedup_key = $1`, key)); err == nil {
			return existing, wo, ErrDuplicate
		}
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	sharedBytes, _ := json.Marshal(shareAttachmentIDs)
	status := e.Status
	if status == "" {
		status = "open"
	}
	trigger := e.TriggerType
	if trigger == "" {
		trigger = "manual"
	}

	var id int64
	err = tx.QueryRow(`
		INSERT INTO work_order_escalations (
			work_order_id, level, trigger_type, target_user_id, requested_by,
			reason, previous_tests_summary, question, shared_attachment_ids,
			status, alert_dedup_key, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$12)
		RETURNING id
	`, e.WorkOrderID, e.Level, trigger, e.TargetUserID, e.RequestedBy,
		e.Reason, e.PreviousTestsSummary, e.Question, sharedBytes,
		status, sqlNullStr(e.AlertDedupKey), now).Scan(&id)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "alert_dedup_key") && e.AlertDedupKey != "" {
			if existing, err2 := scanEscalation(r.db.QueryRow(`SELECT `+escalationSelectCols+escalationFromJoins+` WHERE e.alert_dedup_key = $1`, e.AlertDedupKey)); err2 == nil {
				return existing, wo, ErrDuplicate
			}
		}
		return nil, nil, err
	}

	if setExternalAssignee {
		_, err = tx.Exec(`UPDATE work_orders SET external_assignee_id = $1, updated_at = $2 WHERE id = $3`, e.TargetUserID, now, wo.ID)
		if err != nil {
			return nil, nil, err
		}
		for _, attID := range shareAttachmentIDs {
			_, err = tx.Exec(`UPDATE attachments SET shared_with_external = true WHERE id = $1 AND work_order_id = $2`, attID, wo.ID)
			if err != nil {
				return nil, nil, err
			}
		}
	}

	nextStatus := wo.Status
	if moveToEscalated && wo.Status != "escalada" && models.CanTransitionWorkOrder(wo.Status, "escalada") {
		nextStatus = "escalada"
	}
	_, err = tx.Exec(`UPDATE work_orders SET status = $1, version = version + 1, updated_at = $2 WHERE id = $3`, nextStatus, now, wo.ID)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	createdE, err := r.GetEscalationByID(id)
	if err != nil {
		return nil, nil, err
	}
	updatedWO, err := r.GetWorkOrderByID(wo.ID)
	if err != nil {
		return nil, nil, err
	}
	return createdE, updatedWO, nil
}

func (r *PostgresFieldServiceRepository) GetEscalationByID(id int64) (*models.WorkOrderEscalation, error) {
	return scanEscalation(r.db.QueryRow(`SELECT `+escalationSelectCols+escalationFromJoins+` WHERE e.id = $1`, id))
}

func (r *PostgresFieldServiceRepository) ListEscalations(workOrderID *int64, targetUserID *int64, onlyLevel string) ([]models.WorkOrderEscalation, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if workOrderID != nil {
		where = append(where, fmt.Sprintf("e.work_order_id = $%d", idx))
		args = append(args, *workOrderID)
		idx++
	}
	if targetUserID != nil {
		where = append(where, fmt.Sprintf("e.target_user_id = $%d", idx))
		args = append(args, *targetUserID)
		idx++
	}
	if lvl := strings.ToLower(strings.TrimSpace(onlyLevel)); lvl != "" {
		where = append(where, fmt.Sprintf("LOWER(e.level) = $%d", idx))
		args = append(args, lvl)
		idx++
	}
	rows, err := r.db.Query(`SELECT `+escalationSelectCols+escalationFromJoins+` WHERE `+strings.Join(where, " AND ")+` ORDER BY e.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.WorkOrderEscalation{}
	for rows.Next() {
		e, err := scanEscalation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *e)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) UpdateEscalationStatus(id int64, status string, actorID int64, responseText string, suspensionReason string) (*models.WorkOrderEscalation, error) {
	now := time.Now().UTC()
	st := strings.ToLower(strings.TrimSpace(status))
	_, err := r.db.Exec(`
		UPDATE work_order_escalations
		SET status = $1,
		    acknowledged_at = CASE WHEN $1 = 'acknowledged' AND acknowledged_at IS NULL THEN $2 ELSE acknowledged_at END,
		    response_text = CASE WHEN $3 <> '' THEN $3 ELSE response_text END,
		    responded_by = CASE WHEN $3 <> '' THEN $4 ELSE responded_by END,
		    responded_at = CASE WHEN $3 <> '' THEN $2 ELSE responded_at END,
		    suspension_reason = CASE WHEN $5 <> '' THEN $5 ELSE suspension_reason END,
		    updated_at = $2
		WHERE id = $6
	`, st, now, strings.TrimSpace(responseText), actorID, strings.TrimSpace(suspensionReason), id)
	if err != nil {
		return nil, err
	}
	return r.GetEscalationByID(id)
}

func (r *PostgresFieldServiceRepository) CreateEscalationAlertIfNew(alert *models.EscalationAlert) (bool, *models.EscalationAlert, error) {
	now := time.Now().UTC()
	k := strings.TrimSpace(alert.DedupKey)
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO escalation_alerts (work_order_id, alert_type, dedup_key, target_user_id, message, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (dedup_key) DO NOTHING
		RETURNING id
	`, alert.WorkOrderID, alert.AlertType, k, alert.TargetUserID, alert.Message, now).Scan(&id)
	if err == sql.ErrNoRows {
		// Ya existía esta alerta deduplicada
		var existing models.EscalationAlert
		var tUID sql.NullInt64
		_ = r.db.QueryRow(`
			SELECT a.id, a.work_order_id, COALESCE(w.code, ''), a.alert_type, a.dedup_key, a.target_user_id, a.message, a.created_at
			FROM escalation_alerts a LEFT JOIN work_orders w ON w.id = a.work_order_id
			WHERE a.dedup_key = $1
		`, k).Scan(&existing.ID, &existing.WorkOrderID, &existing.WorkOrderCode, &existing.AlertType, &existing.DedupKey, &tUID, &existing.Message, &existing.CreatedAt)
		if tUID.Valid {
			v := tUID.Int64
			existing.TargetUserID = &v
		}
		existing.CreatedAt = existing.CreatedAt.UTC()
		return false, &existing, nil
	}
	if err != nil {
		return false, nil, err
	}
	cp := *alert
	cp.ID = id
	cp.DedupKey = k
	cp.CreatedAt = now
	return true, &cp, nil
}

func (r *PostgresFieldServiceRepository) ListEscalationAlerts(workOrderID *int64, limit int) ([]models.EscalationAlert, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if workOrderID != nil {
		rows, err = r.db.Query(`
			SELECT a.id, a.work_order_id, COALESCE(w.code, ''), a.alert_type, a.dedup_key, a.target_user_id, a.message, a.created_at
			FROM escalation_alerts a LEFT JOIN work_orders w ON w.id = a.work_order_id
			WHERE a.work_order_id = $1
			ORDER BY a.id DESC LIMIT $2
		`, *workOrderID, limit)
	} else {
		rows, err = r.db.Query(`
			SELECT a.id, a.work_order_id, COALESCE(w.code, ''), a.alert_type, a.dedup_key, a.target_user_id, a.message, a.created_at
			FROM escalation_alerts a LEFT JOIN work_orders w ON w.id = a.work_order_id
			ORDER BY a.id DESC LIMIT $1
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.EscalationAlert{}
	for rows.Next() {
		var a models.EscalationAlert
		var tUID sql.NullInt64
		if err := rows.Scan(&a.ID, &a.WorkOrderID, &a.WorkOrderCode, &a.AlertType, &a.DedupKey, &tUID, &a.Message, &a.CreatedAt); err != nil {
			return nil, err
		}
		if tUID.Valid {
			v := tUID.Int64
			a.TargetUserID = &v
		}
		a.CreatedAt = a.CreatedAt.UTC()
		out = append(out, a)
	}
	return out, nil
}

func sqlNullStr(s string) sql.NullString {
	if strings.TrimSpace(s) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

// ---------- US-27: Mesa Técnica (Consultas y Opiniones) en PostgreSQL ----------

func (r *PostgresFieldServiceRepository) loadConsultationDetails(c *models.Consultation) error {
	pRows, err := r.db.Query(`
		SELECT p.id, p.consultation_id, p.user_id, COALESCE(u.full_name, ''), COALESCE(u.role, ''),
		       p.notified_at, p.acknowledged_at, p.latest_stance, p.last_responded_at
		FROM consultation_participants p
		LEFT JOIN users u ON u.id = p.user_id
		WHERE p.consultation_id = $1
		ORDER BY p.id ASC
	`, c.ID)
	if err != nil {
		return err
	}
	defer pRows.Close()
	parts := []models.ConsultationParticipant{}
	for pRows.Next() {
		var p models.ConsultationParticipant
		var ackAt, respAt sql.NullTime
		if err := pRows.Scan(&p.ID, &p.ConsultationID, &p.UserID, &p.UserName, &p.UserRole, &p.NotifiedAt, &ackAt, &p.LatestStance, &respAt); err != nil {
			return err
		}
		p.NotifiedAt = p.NotifiedAt.UTC()
		if ackAt.Valid {
			t := ackAt.Time.UTC()
			p.AcknowledgedAt = &t
		}
		if respAt.Valid {
			t := respAt.Time.UTC()
			p.LastRespondedAt = &t
		}
		parts = append(parts, p)
	}
	c.Participants = parts

	oRows, err := r.db.Query(`
		SELECT o.id, o.consultation_id, o.author_id, COALESCE(u.full_name, ''), COALESCE(u.role, ''),
		       o.stance, COALESCE(o.rationale, ''), COALESCE(o.alternative_proposal, ''), o.created_at
		FROM consultation_opinions o
		LEFT JOIN users u ON u.id = o.author_id
		WHERE o.consultation_id = $1
		ORDER BY o.id ASC
	`, c.ID)
	if err != nil {
		return err
	}
	defer oRows.Close()
	ops := []models.ConsultationOpinion{}
	for oRows.Next() {
		var o models.ConsultationOpinion
		if err := oRows.Scan(&o.ID, &o.ConsultationID, &o.AuthorID, &o.AuthorName, &o.AuthorRole, &o.Stance, &o.Rationale, &o.AlternativeProposal, &o.CreatedAt); err != nil {
			return err
		}
		o.CreatedAt = o.CreatedAt.UTC()
		ops = append(ops, o)
	}
	c.Opinions = ops
	c.Summary = models.ComputeConsultationSummary(c, time.Now().UTC())
	return nil
}

const consultationSelectCols = `
	c.id, c.work_order_id, COALESCE(w.code, ''), COALESCE(w.title, ''),
	c.created_by, COALESCE(uc.full_name, ''), COALESCE(uc.role, ''),
	c.question, COALESCE(c.proposal, ''), c.alternatives_json,
	COALESCE(c.rationale, ''), COALESCE(c.risks, ''), c.evidence_attachment_ids,
	c.due_at, c.status, COALESCE(c.resolution_notes, ''),
	c.resolved_by, COALESCE(ur.full_name, ''), c.resolved_at,
	c.created_at, c.updated_at
`

const consultationFromJoins = `
	FROM consultations c
	LEFT JOIN work_orders w ON w.id = c.work_order_id
	LEFT JOIN users uc ON uc.id = c.created_by
	LEFT JOIN users ur ON ur.id = c.resolved_by
`

func scanConsultationRow(s interface{ Scan(dest ...interface{}) error }) (*models.Consultation, error) {
	var c models.Consultation
	var altBytes, evBytes []byte
	var dueAt, resAt sql.NullTime
	var resBy sql.NullInt64
	if err := s.Scan(
		&c.ID, &c.WorkOrderID, &c.WorkOrderCode, &c.WorkOrderTitle,
		&c.CreatedBy, &c.CreatedByName, &c.CreatedByRole,
		&c.Question, &c.Proposal, &altBytes,
		&c.Rationale, &c.Risks, &evBytes,
		&dueAt, &c.Status, &c.ResolutionNotes,
		&resBy, &c.ResolvedByName, &resAt,
		&c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(altBytes) > 0 {
		_ = json.Unmarshal(altBytes, &c.Alternatives)
	}
	if c.Alternatives == nil {
		c.Alternatives = []string{}
	}
	if len(evBytes) > 0 {
		_ = json.Unmarshal(evBytes, &c.EvidenceAttachmentIDs)
	}
	if c.EvidenceAttachmentIDs == nil {
		c.EvidenceAttachmentIDs = []string{}
	}
	if dueAt.Valid {
		t := dueAt.Time.UTC()
		c.DueAt = &t
	}
	if resBy.Valid {
		v := resBy.Int64
		c.ResolvedBy = &v
	}
	if resAt.Valid {
		t := resAt.Time.UTC()
		c.ResolvedAt = &t
	}
	c.CreatedAt = c.CreatedAt.UTC()
	c.UpdatedAt = c.UpdatedAt.UTC()
	return &c, nil
}

func (r *PostgresFieldServiceRepository) CreateConsultation(c *models.Consultation, participantUserIDs []int64, moveToReview bool) (*models.Consultation, *models.WorkOrder, error) {
	wo, err := r.GetWorkOrderByID(c.WorkOrderID)
	if err != nil {
		return nil, nil, err
	}
	tx, err := r.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	altJSON, _ := json.Marshal(c.Alternatives)
	if len(c.Alternatives) == 0 {
		altJSON = []byte("[]")
	}
	evJSON, _ := json.Marshal(c.EvidenceAttachmentIDs)
	if len(c.EvidenceAttachmentIDs) == 0 {
		evJSON = []byte("[]")
	}
	st := c.Status
	if st == "" {
		st = "open"
	}

	var id int64
	err = tx.QueryRow(`
		INSERT INTO consultations (
			work_order_id, created_by, question, proposal, alternatives_json,
			rationale, risks, evidence_attachment_ids, due_at, status, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING id
	`, c.WorkOrderID, c.CreatedBy, c.Question, c.Proposal, string(altJSON),
		c.Rationale, c.Risks, string(evJSON), c.DueAt, st, now, now,
	).Scan(&id)
	if err != nil {
		return nil, nil, err
	}

	seen := make(map[int64]bool)
	for _, uid := range participantUserIDs {
		if uid <= 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		_, err = tx.Exec(`
			INSERT INTO consultation_participants (consultation_id, user_id, notified_at, latest_stance)
			VALUES ($1,$2,$3,'pendiente')
			ON CONFLICT (consultation_id, user_id) DO NOTHING
		`, id, uid, now)
		if err != nil {
			return nil, nil, err
		}
	}

	if moveToReview && wo.Status != "en_revision" && models.CanTransitionWorkOrder(wo.Status, "en_revision") {
		_, err = tx.Exec(`UPDATE work_orders SET status = 'en_revision', version = version + 1, updated_at = $1 WHERE id = $2`, now, wo.ID)
		if err != nil {
			return nil, nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	createdC, err := r.GetConsultationByID(id)
	if err != nil {
		return nil, nil, err
	}
	updatedWO, err := r.GetWorkOrderByID(wo.ID)
	if err != nil {
		return nil, nil, err
	}
	return createdC, updatedWO, nil
}

func (r *PostgresFieldServiceRepository) GetConsultationByID(id int64) (*models.Consultation, error) {
	c, err := scanConsultationRow(r.db.QueryRow(`SELECT `+consultationSelectCols+consultationFromJoins+` WHERE c.id = $1`, id))
	if err != nil {
		return nil, err
	}
	if err := r.loadConsultationDetails(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *PostgresFieldServiceRepository) ListConsultations(workOrderID *int64, participantUserID *int64, status string) ([]models.Consultation, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if workOrderID != nil {
		where = append(where, fmt.Sprintf("c.work_order_id = $%d", idx))
		args = append(args, *workOrderID)
		idx++
	}
	if st := strings.ToLower(strings.TrimSpace(status)); st != "" {
		where = append(where, fmt.Sprintf("LOWER(c.status) = $%d", idx))
		args = append(args, st)
		idx++
	}
	if participantUserID != nil {
		where = append(where, fmt.Sprintf("(c.created_by = $%d OR EXISTS (SELECT 1 FROM consultation_participants p WHERE p.consultation_id = c.id AND p.user_id = $%d))", idx, idx))
		args = append(args, *participantUserID)
		idx++
	}
	rows, err := r.db.Query(`SELECT `+consultationSelectCols+consultationFromJoins+` WHERE `+strings.Join(where, " AND ")+` ORDER BY c.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Consultation{}
	for rows.Next() {
		c, err := scanConsultationRow(rows)
		if err != nil {
			return nil, err
		}
		if err := r.loadConsultationDetails(c); err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) AcknowledgeConsultation(consultationID int64, userID int64) (*models.Consultation, error) {
	now := time.Now().UTC()
	_, err := r.db.Exec(`
		INSERT INTO consultation_participants (consultation_id, user_id, notified_at, acknowledged_at, latest_stance)
		VALUES ($1, $2, $3, $3, 'pendiente')
		ON CONFLICT (consultation_id, user_id)
		DO UPDATE SET acknowledged_at = COALESCE(consultation_participants.acknowledged_at, $3)
	`, consultationID, userID, now)
	if err != nil {
		return nil, err
	}
	_, _ = r.db.Exec(`UPDATE consultations SET updated_at = $1 WHERE id = $2`, now, consultationID)
	return r.GetConsultationByID(consultationID)
}

func (r *PostgresFieldServiceRepository) RecordConsultationOpinion(op *models.ConsultationOpinion) (*models.ConsultationOpinion, *models.Consultation, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	var opID int64
	err = tx.QueryRow(`
		INSERT INTO consultation_opinions (consultation_id, author_id, stance, rationale, alternative_proposal, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id
	`, op.ConsultationID, op.AuthorID, op.Stance, op.Rationale, op.AlternativeProposal, now).Scan(&opID)
	if err != nil {
		return nil, nil, err
	}

	_, err = tx.Exec(`
		INSERT INTO consultation_participants (consultation_id, user_id, notified_at, acknowledged_at, latest_stance, last_responded_at)
		VALUES ($1, $2, $3, $3, $4, $3)
		ON CONFLICT (consultation_id, user_id)
		DO UPDATE SET
			acknowledged_at = COALESCE(consultation_participants.acknowledged_at, $3),
			latest_stance = $4,
			last_responded_at = $3
	`, op.ConsultationID, op.AuthorID, now, op.Stance)
	if err != nil {
		return nil, nil, err
	}

	_, err = tx.Exec(`UPDATE consultations SET updated_at = $1 WHERE id = $2`, now, op.ConsultationID)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	updatedC, err := r.GetConsultationByID(op.ConsultationID)
	if err != nil {
		return nil, nil, err
	}
	cpOp := *op
	cpOp.ID = opID
	cpOp.CreatedAt = now
	for _, o := range updatedC.Opinions {
		if o.ID == opID {
			cpOp = o
			break
		}
	}
	return &cpOp, updatedC, nil
}

func (r *PostgresFieldServiceRepository) ResolveConsultation(consultationID int64, resolvedBy int64, resolutionNotes string, moveToPendingDecision bool) (*models.Consultation, *models.WorkOrder, error) {
	c, err := r.GetConsultationByID(consultationID)
	if err != nil {
		return nil, nil, err
	}
	wo, err := r.GetWorkOrderByID(c.WorkOrderID)
	if err != nil {
		return nil, nil, err
	}
	now := time.Now().UTC()
	_, err = r.db.Exec(`
		UPDATE consultations
		SET status = 'resolved', resolution_notes = $1, resolved_by = $2, resolved_at = $3, updated_at = $3
		WHERE id = $4
	`, strings.TrimSpace(resolutionNotes), resolvedBy, now, consultationID)
	if err != nil {
		return nil, nil, err
	}
	if moveToPendingDecision && wo.Status != "pendiente_decision" && models.CanTransitionWorkOrder(wo.Status, "pendiente_decision") {
		_, _ = r.db.Exec(`UPDATE work_orders SET status = 'pendiente_decision', version = version + 1, updated_at = $1 WHERE id = $2`, now, wo.ID)
	}
	updatedC, err := r.GetConsultationByID(consultationID)
	if err != nil {
		return nil, nil, err
	}
	updatedWO, err := r.GetWorkOrderByID(wo.ID)
	if err != nil {
		return nil, nil, err
	}
	return updatedC, updatedWO, nil
}

// ---------- US-28: Decisiones Versionadas y Autoridad Delegada en PostgreSQL ----------

func (r *PostgresFieldServiceRepository) GetDelegationSettings() (models.DelegationSettings, error) {
	now := time.Now().UTC()
	_, _ = r.db.Exec(`INSERT INTO delegation_settings (id, active, updated_at) VALUES (1, false, $1) ON CONFLICT (id) DO NOTHING`, now)
	var s models.DelegationSettings
	var actBy sql.NullInt64
	var validUntil sql.NullTime
	err := r.db.QueryRow(`
		SELECT d.active, d.activated_by, COALESCE(u.full_name, ''), COALESCE(d.reason, ''),
		       d.valid_until, COALESCE(d.technical_limit_notes, ''), COALESCE(d.economic_limit_notes, ''), d.updated_at
		FROM delegation_settings d
		LEFT JOIN users u ON u.id = d.activated_by
		WHERE d.id = 1
	`).Scan(&s.Active, &actBy, &s.ActivatedByName, &s.Reason, &validUntil, &s.TechnicalLimitNotes, &s.EconomicLimitNotes, &s.UpdatedAt)
	if err != nil {
		return models.DelegationSettings{Active: false, UpdatedAt: now}, err
	}
	if actBy.Valid {
		v := actBy.Int64
		s.ActivatedBy = &v
	}
	if validUntil.Valid {
		t := validUntil.Time.UTC()
		s.ValidUntil = &t
	}
	s.UpdatedAt = s.UpdatedAt.UTC()
	return s, nil
}

func (r *PostgresFieldServiceRepository) UpdateDelegationSettings(settings models.DelegationSettings) (models.DelegationSettings, error) {
	now := time.Now().UTC()
	_, err := r.db.Exec(`
		INSERT INTO delegation_settings (id, active, activated_by, reason, valid_until, technical_limit_notes, economic_limit_notes, updated_at)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			active = EXCLUDED.active,
			activated_by = EXCLUDED.activated_by,
			reason = EXCLUDED.reason,
			valid_until = EXCLUDED.valid_until,
			technical_limit_notes = CASE WHEN EXCLUDED.technical_limit_notes <> '' THEN EXCLUDED.technical_limit_notes ELSE delegation_settings.technical_limit_notes END,
			economic_limit_notes = CASE WHEN EXCLUDED.economic_limit_notes <> '' THEN EXCLUDED.economic_limit_notes ELSE delegation_settings.economic_limit_notes END,
			updated_at = EXCLUDED.updated_at
	`, settings.Active, settings.ActivatedBy, settings.Reason, settings.ValidUntil, settings.TechnicalLimitNotes, settings.EconomicLimitNotes, now)
	if err != nil {
		return settings, err
	}
	return r.GetDelegationSettings()
}

const decisionSelectCols = `
	d.id, d.work_order_id, COALESCE(w.code, ''), COALESCE(w.title, ''),
	d.consultation_id, d.version, d.proposal, d.scope,
	COALESCE(d.conditions, ''), COALESCE(d.verification_criteria, ''),
	d.executor_user_id, COALESCE(ue.full_name, ''), d.execution_due_at,
	d.requires_financial_auth, d.delegation_used, d.status,
	d.created_by, COALESCE(uc.full_name, ''),
	d.resolved_by, COALESCE(ur.full_name, ''), d.resolved_at,
	d.created_at, d.updated_at
`

const decisionFromJoins = `
	FROM decisions d
	LEFT JOIN work_orders w ON w.id = d.work_order_id
	LEFT JOIN users uc ON uc.id = d.created_by
	LEFT JOIN users ue ON ue.id = d.executor_user_id
	LEFT JOIN users ur ON ur.id = d.resolved_by
`

func scanDecisionRow(s interface{ Scan(dest ...interface{}) error }) (*models.Decision, error) {
	var d models.Decision
	var consultID, execID, resBy sql.NullInt64
	var execDue, resAt sql.NullTime
	if err := s.Scan(
		&d.ID, &d.WorkOrderID, &d.WorkOrderCode, &d.WorkOrderTitle,
		&consultID, &d.Version, &d.Proposal, &d.Scope,
		&d.Conditions, &d.VerificationCriteria,
		&execID, &d.ExecutorUserName, &execDue,
		&d.RequiresFinancialAuth, &d.DelegationUsed, &d.Status,
		&d.CreatedBy, &d.CreatedByName,
		&resBy, &d.ResolvedByName, &resAt,
		&d.CreatedAt, &d.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if consultID.Valid {
		v := consultID.Int64
		d.ConsultationID = &v
	}
	if execID.Valid {
		v := execID.Int64
		d.ExecutorUserID = &v
	}
	if execDue.Valid {
		t := execDue.Time.UTC()
		d.ExecutionDueAt = &t
	}
	if resBy.Valid {
		v := resBy.Int64
		d.ResolvedBy = &v
	}
	if resAt.Valid {
		t := resAt.Time.UTC()
		d.ResolvedAt = &t
	}
	d.CreatedAt = d.CreatedAt.UTC()
	d.UpdatedAt = d.UpdatedAt.UTC()
	return &d, nil
}

func (r *PostgresFieldServiceRepository) loadDecisionApprovals(d *models.Decision) error {
	rows, err := r.db.Query(`
		SELECT a.id, a.decision_id, a.decision_version, a.approver_id,
		       COALESCE(u.full_name, ''), COALESCE(u.role, ''),
		       a.resolution, COALESCE(a.comment, ''), a.delegated,
		       a.invalidated, COALESCE(a.invalidated_reason, ''), a.created_at
		FROM decision_approvals a
		LEFT JOIN users u ON u.id = a.approver_id
		WHERE a.decision_id = $1
		ORDER BY a.id ASC
	`, d.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	apps := []models.DecisionApproval{}
	for rows.Next() {
		var a models.DecisionApproval
		if err := rows.Scan(
			&a.ID, &a.DecisionID, &a.DecisionVersion, &a.ApproverID,
			&a.ApproverName, &a.ApproverRole,
			&a.Resolution, &a.Comment, &a.Delegated,
			&a.Invalidated, &a.InvalidatedReason, &a.CreatedAt,
		); err != nil {
			return err
		}
		a.CreatedAt = a.CreatedAt.UTC()
		apps = append(apps, a)
	}
	d.Approvals = apps
	deleg, _ := r.GetDelegationSettings()
	d.Summary = models.ComputeDecisionSummary(d, deleg, time.Now().UTC())
	return nil
}

func (r *PostgresFieldServiceRepository) CreateDecision(d *models.Decision, moveToPendingDecision bool) (*models.Decision, *models.WorkOrder, error) {
	wo, err := r.GetWorkOrderByID(d.WorkOrderID)
	if err != nil {
		return nil, nil, err
	}
	tx, err := r.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC()
	scope := d.Scope
	if scope == "" {
		scope = "tecnica"
	}
	var id int64
	err = tx.QueryRow(`
		INSERT INTO decisions (
			work_order_id, consultation_id, version, proposal, scope,
			conditions, verification_criteria, executor_user_id, execution_due_at,
			requires_financial_auth, delegation_used, status, created_by, created_at, updated_at
		) VALUES ($1,$2,1,$3,$4,$5,$6,$7,$8,$9,false,'pending_approval',$10,$11,$12)
		RETURNING id
	`, d.WorkOrderID, d.ConsultationID, d.Proposal, scope,
		d.Conditions, d.VerificationCriteria, d.ExecutorUserID, d.ExecutionDueAt,
		d.RequiresFinancialAuth, d.CreatedBy, now, now,
	).Scan(&id)
	if err != nil {
		return nil, nil, err
	}
	if moveToPendingDecision && wo.Status != "pendiente_decision" && models.CanTransitionWorkOrder(wo.Status, "pendiente_decision") {
		_, err = tx.Exec(`UPDATE work_orders SET status = 'pendiente_decision', version = version + 1, updated_at = $1 WHERE id = $2`, now, wo.ID)
		if err != nil {
			return nil, nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	createdD, err := r.GetDecisionByID(id)
	if err != nil {
		return nil, nil, err
	}
	updatedWO, err := r.GetWorkOrderByID(wo.ID)
	if err != nil {
		return nil, nil, err
	}
	return createdD, updatedWO, nil
}

func (r *PostgresFieldServiceRepository) GetDecisionByID(id int64) (*models.Decision, error) {
	d, err := scanDecisionRow(r.db.QueryRow(`SELECT `+decisionSelectCols+decisionFromJoins+` WHERE d.id = $1`, id))
	if err != nil {
		return nil, err
	}
	if err := r.loadDecisionApprovals(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (r *PostgresFieldServiceRepository) ListDecisions(workOrderID *int64, status string) ([]models.Decision, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if workOrderID != nil {
		where = append(where, fmt.Sprintf("d.work_order_id = $%d", idx))
		args = append(args, *workOrderID)
		idx++
	}
	if st := strings.ToLower(strings.TrimSpace(status)); st != "" {
		where = append(where, fmt.Sprintf("LOWER(d.status) = $%d", idx))
		args = append(args, st)
		idx++
	}
	rows, err := r.db.Query(`SELECT `+decisionSelectCols+decisionFromJoins+` WHERE `+strings.Join(where, " AND ")+` ORDER BY d.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Decision{}
	for rows.Next() {
		d, err := scanDecisionRow(rows)
		if err != nil {
			return nil, err
		}
		if err := r.loadDecisionApprovals(d); err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) UpdateDecisionProposal(id int64, expectedVersion int, patch *models.Decision) (*models.Decision, int, error) {
	cur, err := r.GetDecisionByID(id)
	if err != nil {
		return nil, 0, err
	}
	if expectedVersion > 0 && cur.Version != expectedVersion {
		return nil, 0, fmt.Errorf("%w: versión esperada %d, versión actual %d", ErrVersionConflict, expectedVersion, cur.Version)
	}
	tx, err := r.db.Begin()
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	newVer := cur.Version + 1
	proposal := cur.Proposal
	if strings.TrimSpace(patch.Proposal) != "" {
		proposal = strings.TrimSpace(patch.Proposal)
	}
	scope := cur.Scope
	if strings.TrimSpace(patch.Scope) != "" {
		scope = strings.ToLower(strings.TrimSpace(patch.Scope))
	}
	conds := cur.Conditions
	if patch.Conditions != "" {
		conds = strings.TrimSpace(patch.Conditions)
	}
	verCrit := cur.VerificationCriteria
	if patch.VerificationCriteria != "" {
		verCrit = strings.TrimSpace(patch.VerificationCriteria)
	}
	execID := cur.ExecutorUserID
	if patch.ExecutorUserID != nil {
		execID = patch.ExecutorUserID
	}
	execDue := cur.ExecutionDueAt
	if patch.ExecutionDueAt != nil {
		execDue = patch.ExecutionDueAt
	}
	reqFin := patch.RequiresFinancialAuth || scope == "economica" || scope == "excepcion"

	_, err = tx.Exec(`
		UPDATE decisions
		SET version = $1, proposal = $2, scope = $3, conditions = $4, verification_criteria = $5,
		    executor_user_id = $6, execution_due_at = $7, requires_financial_auth = $8,
		    delegation_used = false, status = 'pending_approval', resolved_by = NULL, resolved_at = NULL, updated_at = $9
		WHERE id = $10
	`, newVer, proposal, scope, conds, verCrit, execID, execDue, reqFin, now, id)
	if err != nil {
		return nil, 0, err
	}

	reason := fmt.Sprintf("Propuesta editada a nueva versión v%d", newVer)
	res, err := tx.Exec(`
		UPDATE decision_approvals
		SET invalidated = true, invalidated_reason = $1
		WHERE decision_id = $2 AND invalidated = false
	`, reason, id)
	if err != nil {
		return nil, 0, err
	}
	invCount64, _ := res.RowsAffected()

	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	updated, err := r.GetDecisionByID(id)
	if err != nil {
		return nil, 0, err
	}
	return updated, int(invCount64), nil
}

func (r *PostgresFieldServiceRepository) RecordDecisionApproval(approval *models.DecisionApproval, newDecisionStatus string, delegationUsed bool, moveWOToExecution bool) (*models.DecisionApproval, *models.Decision, *models.WorkOrder, error) {
	cur, err := r.GetDecisionByID(approval.DecisionID)
	if err != nil {
		return nil, nil, nil, err
	}
	wo, err := r.GetWorkOrderByID(cur.WorkOrderID)
	if err != nil {
		return nil, nil, nil, err
	}
	tx, err := r.db.Begin()
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	var appID int64
	err = tx.QueryRow(`
		INSERT INTO decision_approvals (decision_id, decision_version, approver_id, resolution, comment, delegated, invalidated, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,false,$7)
		RETURNING id
	`, approval.DecisionID, cur.Version, approval.ApproverID, approval.Resolution, approval.Comment, approval.Delegated, now).Scan(&appID)
	if err != nil {
		return nil, nil, nil, err
	}

	st := cur.Status
	if strings.TrimSpace(newDecisionStatus) != "" {
		st = strings.ToLower(strings.TrimSpace(newDecisionStatus))
	}
	delegUsed := cur.DelegationUsed || delegationUsed
	if st == "approved" || st == "rejected" {
		_, err = tx.Exec(`UPDATE decisions SET status = $1, delegation_used = $2, resolved_by = $3, resolved_at = $4, updated_at = $4 WHERE id = $5`, st, delegUsed, approval.ApproverID, now, cur.ID)
	} else {
		_, err = tx.Exec(`UPDATE decisions SET status = $1, delegation_used = $2, updated_at = $3 WHERE id = $4`, st, delegUsed, now, cur.ID)
	}
	if err != nil {
		return nil, nil, nil, err
	}

	if moveWOToExecution && wo.Status != "en_ejecucion" && models.CanTransitionWorkOrder(wo.Status, "en_ejecucion") {
		_, err = tx.Exec(`UPDATE work_orders SET status = 'en_ejecucion', version = version + 1, updated_at = $1 WHERE id = $2`, now, wo.ID)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, nil, err
	}
	updatedD, err := r.GetDecisionByID(cur.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	updatedWO, err := r.GetWorkOrderByID(wo.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	cpA := *approval
	cpA.ID = appID
	cpA.DecisionVersion = cur.Version
	cpA.CreatedAt = now
	for _, a := range updatedD.Approvals {
		if a.ID == appID {
			cpA = a
			break
		}
	}
	return &cpA, updatedD, updatedWO, nil
}

// ---------- US-29: Notificaciones Internas en PostgreSQL ----------

func (r *PostgresFieldServiceRepository) CreateNotification(n *models.InternalNotification) (*models.InternalNotification, error) {
	now := time.Now().UTC()
	cat := n.Category
	if cat == "" {
		cat = "system"
	}
	sev := n.Severity
	if sev == "" {
		sev = "info"
	}
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO internal_notifications (
			user_id, category, severity, title, message, entity_type, entity_id, work_order_id, link_path, is_read, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,false,$10)
		RETURNING id
	`, n.UserID, cat, sev, n.Title, n.Message, n.EntityType, n.EntityID, n.WorkOrderID, n.LinkPath, now).Scan(&id)
	if err != nil {
		return nil, err
	}
	cp := *n
	cp.ID = id
	cp.Category = cat
	cp.Severity = sev
	cp.CreatedAt = now
	return &cp, nil
}

func (r *PostgresFieldServiceRepository) ListUserNotifications(userID int64, unreadOnly bool, limit int) ([]models.InternalNotification, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var unread int
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM internal_notifications WHERE user_id = $1 AND is_read = false`, userID).Scan(&unread)

	q := `
		SELECT n.id, n.user_id, n.category, n.severity, n.title, n.message,
		       COALESCE(n.entity_type, ''), COALESCE(n.entity_id, ''), n.work_order_id,
		       COALESCE(w.code, ''), COALESCE(n.link_path, ''), n.is_read, n.read_at, n.created_at
		FROM internal_notifications n
		LEFT JOIN work_orders w ON w.id = n.work_order_id
		WHERE n.user_id = $1
	`
	if unreadOnly {
		q += ` AND n.is_read = false`
	}
	q += ` ORDER BY n.id DESC LIMIT $2`

	rows, err := r.db.Query(q, userID, limit)
	if err != nil {
		return nil, unread, err
	}
	defer rows.Close()
	out := []models.InternalNotification{}
	for rows.Next() {
		var n models.InternalNotification
		var woID sql.NullInt64
		var readAt sql.NullTime
		if err := rows.Scan(
			&n.ID, &n.UserID, &n.Category, &n.Severity, &n.Title, &n.Message,
			&n.EntityType, &n.EntityID, &woID,
			&n.WorkOrderCode, &n.LinkPath, &n.IsRead, &readAt, &n.CreatedAt,
		); err != nil {
			return nil, unread, err
		}
		if woID.Valid {
			v := woID.Int64
			n.WorkOrderID = &v
		}
		if readAt.Valid {
			t := readAt.Time.UTC()
			n.ReadAt = &t
		}
		n.CreatedAt = n.CreatedAt.UTC()
		out = append(out, n)
	}
	return out, unread, nil
}

func (r *PostgresFieldServiceRepository) MarkNotificationRead(userID int64, notificationID int64) error {
	res, err := r.db.Exec(`
		UPDATE internal_notifications SET is_read = true, read_at = COALESCE(read_at, $1)
		WHERE id = $2 AND user_id = $3
	`, time.Now().UTC(), notificationID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresFieldServiceRepository) MarkAllNotificationsRead(userID int64) (int, error) {
	res, err := r.db.Exec(`
		UPDATE internal_notifications SET is_read = true, read_at = COALESCE(read_at, $1)
		WHERE user_id = $2 AND is_read = false
	`, time.Now().UTC(), userID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// ============================================================================
// US-30: Biblioteca de Procedimientos Versionados y Pasos por OT en PostgreSQL
// ============================================================================

const guideVersionSelectCols = `
	v.id, v.guide_id, COALESCE(g.reference_code, ''), v.revision, v.status,
	COALESCE(v.scope, ''), COALESCE(v.safety_prerequisites, ''), COALESCE(v.tools_required, ''),
	v.steps_json, COALESCE(v.manual_reference, ''), COALESCE(v.confirmed_solution, ''),
	v.source_work_order_id, v.author_id, COALESCE(ua.full_name, ''),
	v.reviewer_id, COALESCE(ur.full_name, ''), COALESCE(v.review_notes, ''),
	v.reviewed_at, v.validated_at, v.archived_at, v.created_at, v.updated_at
`

const guideVersionFromJoins = `
	FROM guide_versions v
	LEFT JOIN technical_guides g ON g.id = v.guide_id
	LEFT JOIN users ua ON ua.id = v.author_id
	LEFT JOIN users ur ON ur.id = v.reviewer_id
`

func scanGuideVersionRow(s interface{ Scan(dest ...interface{}) error }) (*models.GuideVersion, error) {
	var v models.GuideVersion
	var stepsBytes []byte
	var srcWO, revID sql.NullInt64
	var revAt, valAt, archAt sql.NullTime
	if err := s.Scan(
		&v.ID, &v.GuideID, &v.ReferenceCode, &v.Revision, &v.Status,
		&v.Scope, &v.SafetyPrerequisites, &v.ToolsRequired,
		&stepsBytes, &v.ManualReference, &v.ConfirmedSolution,
		&srcWO, &v.AuthorID, &v.AuthorName,
		&revID, &v.ReviewerName, &v.ReviewNotes,
		&revAt, &valAt, &archAt, &v.CreatedAt, &v.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(stepsBytes) > 0 {
		_ = json.Unmarshal(stepsBytes, &v.Steps)
	}
	if v.Steps == nil {
		v.Steps = []models.GuideStepDefinition{}
	}
	if srcWO.Valid {
		x := srcWO.Int64
		v.SourceWorkOrderID = &x
	}
	if revID.Valid {
		x := revID.Int64
		v.ReviewerID = &x
	}
	if revAt.Valid {
		t := revAt.Time.UTC()
		v.ReviewedAt = &t
	}
	if valAt.Valid {
		t := valAt.Time.UTC()
		v.ValidatedAt = &t
	}
	if archAt.Valid {
		t := archAt.Time.UTC()
		v.ArchivedAt = &t
	}
	v.CreatedAt = v.CreatedAt.UTC()
	v.UpdatedAt = v.UpdatedAt.UTC()
	return &v, nil
}

func (r *PostgresFieldServiceRepository) loadGuideVersionsPG(g *models.TechnicalGuide) error {
	rows, err := r.db.Query(`SELECT `+guideVersionSelectCols+guideVersionFromJoins+` WHERE v.guide_id = $1 ORDER BY v.revision DESC`, g.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	vers := []models.GuideVersion{}
	for rows.Next() {
		v, err := scanGuideVersionRow(rows)
		if err != nil {
			return err
		}
		vers = append(vers, *v)
	}
	g.Versions = vers
	if len(vers) > 0 {
		latest := vers[0]
		g.LatestRevision = latest.Revision
		g.LatestStatus = latest.Status
		g.CurrentVersion = &latest
	}
	return nil
}

func (r *PostgresFieldServiceRepository) ListGuides(filter GuideFilter) ([]models.TechnicalGuide, error) {
	rows, err := r.db.Query(`
		SELECT g.id, g.reference_code, g.manufacturer, g.model, g.modality, g.subsystem,
		       g.fault_codes_json, g.symptom, g.created_by, COALESCE(u.full_name, ''),
		       g.created_at, g.updated_at
		FROM technical_guides g
		LEFT JOIN users u ON u.id = g.created_by
		ORDER BY g.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	q := strings.ToLower(strings.TrimSpace(filter.Query))
	mfg := strings.ToLower(strings.TrimSpace(filter.Manufacturer))
	mdl := strings.ToLower(strings.TrimSpace(filter.Model))
	mod := strings.ToLower(strings.TrimSpace(filter.Modality))
	code := strings.ToLower(strings.TrimSpace(filter.Code))
	sym := strings.ToLower(strings.TrimSpace(filter.Symptom))
	st := strings.ToLower(strings.TrimSpace(filter.Status))

	out := []models.TechnicalGuide{}
	for rows.Next() {
		var g models.TechnicalGuide
		var codesBytes []byte
		if err := rows.Scan(
			&g.ID, &g.ReferenceCode, &g.Manufacturer, &g.Model, &g.Modality, &g.Subsystem,
			&codesBytes, &g.Symptom, &g.CreatedBy, &g.CreatedByName, &g.CreatedAt, &g.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(codesBytes) > 0 {
			_ = json.Unmarshal(codesBytes, &g.FaultCodes)
		}
		if g.FaultCodes == nil {
			g.FaultCodes = []string{}
		}
		g.CreatedAt = g.CreatedAt.UTC()
		g.UpdatedAt = g.UpdatedAt.UTC()
		if err := r.loadGuideVersionsPG(&g); err != nil {
			return nil, err
		}

		if !filter.IncludeArchived && st == "" && strings.EqualFold(g.LatestStatus, "archivado") {
			continue
		}
		if st != "" && !strings.EqualFold(g.LatestStatus, st) {
			continue
		}
		if mfg != "" && !strings.Contains(strings.ToLower(g.Manufacturer), mfg) {
			continue
		}
		if mdl != "" && !strings.Contains(strings.ToLower(g.Model), mdl) {
			continue
		}
		if mod != "" && !strings.EqualFold(g.Modality, mod) {
			continue
		}
		if sym != "" && !strings.Contains(strings.ToLower(g.Symptom+" "+g.Subsystem), sym) {
			continue
		}
		if code != "" {
			matchedCode := strings.Contains(strings.ToLower(g.ReferenceCode), code)
			for _, fc := range g.FaultCodes {
				if strings.Contains(strings.ToLower(fc), code) {
					matchedCode = true
					break
				}
			}
			if !matchedCode {
				continue
			}
		}
		if q != "" {
			manualRef := ""
			if g.CurrentVersion != nil {
				manualRef = g.CurrentVersion.ManualReference
			}
			hay := strings.ToLower(g.ReferenceCode + " " + g.Manufacturer + " " + g.Model + " " + g.Modality + " " + g.Subsystem + " " + g.Symptom + " " + strings.Join(g.FaultCodes, " ") + " " + manualRef)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, g)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) GetGuideByID(id int64) (*models.TechnicalGuide, error) {
	var g models.TechnicalGuide
	var codesBytes []byte
	err := r.db.QueryRow(`
		SELECT g.id, g.reference_code, g.manufacturer, g.model, g.modality, g.subsystem,
		       g.fault_codes_json, g.symptom, g.created_by, COALESCE(u.full_name, ''),
		       g.created_at, g.updated_at
		FROM technical_guides g
		LEFT JOIN users u ON u.id = g.created_by
		WHERE g.id = $1
	`, id).Scan(
		&g.ID, &g.ReferenceCode, &g.Manufacturer, &g.Model, &g.Modality, &g.Subsystem,
		&codesBytes, &g.Symptom, &g.CreatedBy, &g.CreatedByName, &g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(codesBytes) > 0 {
		_ = json.Unmarshal(codesBytes, &g.FaultCodes)
	}
	if g.FaultCodes == nil {
		g.FaultCodes = []string{}
	}
	g.CreatedAt = g.CreatedAt.UTC()
	g.UpdatedAt = g.UpdatedAt.UTC()
	if err := r.loadGuideVersionsPG(&g); err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *PostgresFieldServiceRepository) GetGuideVersionByID(versionID int64) (*models.GuideVersion, error) {
	return scanGuideVersionRow(r.db.QueryRow(`SELECT `+guideVersionSelectCols+guideVersionFromJoins+` WHERE v.id = $1`, versionID))
}

func (r *PostgresFieldServiceRepository) CreateGuideWithInitialVersion(g *models.TechnicalGuide, v *models.GuideVersion) (*models.TechnicalGuide, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC()
	ref := strings.ToUpper(strings.TrimSpace(g.ReferenceCode))
	if ref == "" {
		ref = fmt.Sprintf("GUI-%s-%d", strings.ToUpper(strings.TrimSpace(g.Modality)), now.Unix()%100000)
	}
	codesJSON, _ := json.Marshal(g.FaultCodes)
	if len(g.FaultCodes) == 0 {
		codesJSON = []byte("[]")
	}
	var gid int64
	err = tx.QueryRow(`
		INSERT INTO technical_guides (reference_code, manufacturer, model, modality, subsystem, fault_codes_json, symptom, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$9)
		RETURNING id
	`, ref, g.Manufacturer, g.Model, g.Modality, g.Subsystem, string(codesJSON), g.Symptom, g.CreatedBy, now).Scan(&gid)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	stepsJSON, _ := json.Marshal(v.Steps)
	if len(v.Steps) == 0 {
		stepsJSON = []byte("[]")
	}
	st := v.Status
	if st == "" {
		st = "borrador"
	}
	_, err = tx.Exec(`
		INSERT INTO guide_versions (
			guide_id, revision, status, scope, safety_prerequisites, tools_required,
			steps_json, manual_reference, confirmed_solution, source_work_order_id,
			author_id, created_at, updated_at
		) VALUES ($1, 1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $11)
	`, gid, st, v.Scope, v.SafetyPrerequisites, v.ToolsRequired, string(stepsJSON), v.ManualReference, v.ConfirmedSolution, v.SourceWorkOrderID, v.AuthorID, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetGuideByID(gid)
}

func (r *PostgresFieldServiceRepository) CreateGuideRevision(guideID int64, v *models.GuideVersion) (*models.GuideVersion, *models.TechnicalGuide, error) {
	if _, err := r.GetGuideByID(guideID); err != nil {
		return nil, nil, err
	}
	var maxRev int
	_ = r.db.QueryRow(`SELECT COALESCE(MAX(revision), 0) FROM guide_versions WHERE guide_id = $1`, guideID).Scan(&maxRev)
	now := time.Now().UTC()
	stepsJSON, _ := json.Marshal(v.Steps)
	if len(v.Steps) == 0 {
		stepsJSON = []byte("[]")
	}
	var verID int64
	err := r.db.QueryRow(`
		INSERT INTO guide_versions (
			guide_id, revision, status, scope, safety_prerequisites, tools_required,
			steps_json, manual_reference, confirmed_solution, source_work_order_id,
			author_id, created_at, updated_at
		) VALUES ($1, $2, 'borrador', $3, $4, $5, $6, $7, $8, $9, $10, $11, $11)
		RETURNING id
	`, guideID, maxRev+1, v.Scope, v.SafetyPrerequisites, v.ToolsRequired, string(stepsJSON), v.ManualReference, v.ConfirmedSolution, v.SourceWorkOrderID, v.AuthorID, now).Scan(&verID)
	if err != nil {
		return nil, nil, err
	}
	_, _ = r.db.Exec(`UPDATE technical_guides SET updated_at = $1 WHERE id = $2`, now, guideID)
	ev, err := r.GetGuideVersionByID(verID)
	if err != nil {
		return nil, nil, err
	}
	eg, err := r.GetGuideByID(guideID)
	if err != nil {
		return nil, nil, err
	}
	return ev, eg, nil
}

func (r *PostgresFieldServiceRepository) UpdateDraftGuideVersion(versionID int64, patch *models.GuideVersion) (*models.GuideVersion, error) {
	cur, err := r.GetGuideVersionByID(versionID)
	if err != nil {
		return nil, err
	}
	if cur.Status != "borrador" {
		return nil, fmt.Errorf("%w: una versión en estado '%s' es inmutable; cree una nueva revisión", ErrVersionConflict, cur.Status)
	}
	if patch.Scope != "" {
		cur.Scope = patch.Scope
	}
	if patch.SafetyPrerequisites != "" {
		cur.SafetyPrerequisites = patch.SafetyPrerequisites
	}
	if patch.ToolsRequired != "" {
		cur.ToolsRequired = patch.ToolsRequired
	}
	if patch.ManualReference != "" {
		cur.ManualReference = patch.ManualReference
	}
	if patch.ConfirmedSolution != "" {
		cur.ConfirmedSolution = patch.ConfirmedSolution
	}
	if len(patch.Steps) > 0 {
		cur.Steps = patch.Steps
	}
	stepsJSON, _ := json.Marshal(cur.Steps)
	now := time.Now().UTC()
	_, err = r.db.Exec(`
		UPDATE guide_versions
		SET scope = $1, safety_prerequisites = $2, tools_required = $3,
		    steps_json = $4, manual_reference = $5, confirmed_solution = $6, updated_at = $7
		WHERE id = $8
	`, cur.Scope, cur.SafetyPrerequisites, cur.ToolsRequired, string(stepsJSON), cur.ManualReference, cur.ConfirmedSolution, now, versionID)
	if err != nil {
		return nil, err
	}
	return r.GetGuideVersionByID(versionID)
}

func (r *PostgresFieldServiceRepository) TransitionGuideVersionStatus(versionID int64, toStatus string, reviewerID int64, reviewNotes string) (*models.GuideVersion, error) {
	cur, err := r.GetGuideVersionByID(versionID)
	if err != nil {
		return nil, err
	}
	to := strings.ToLower(strings.TrimSpace(toStatus))
	if !models.CanTransitionGuideStatus(cur.Status, to) {
		return nil, fmt.Errorf("%w: transición de guía no permitida (%s -> %s)", ErrInvalidInput, cur.Status, to)
	}
	now := time.Now().UTC()
	var revPtr interface{}
	var revAtPtr interface{}
	if reviewerID > 0 && (to == "validado" || to == "borrador" || to == "archivado") {
		revPtr = reviewerID
		revAtPtr = now
	}
	_, err = r.db.Exec(`
		UPDATE guide_versions
		SET status = $1,
		    reviewer_id = COALESCE($2, reviewer_id),
		    review_notes = CASE WHEN $3 <> '' THEN $3 ELSE review_notes END,
		    reviewed_at = COALESCE($4, reviewed_at),
		    validated_at = CASE WHEN $1 = 'validado' THEN $5 ELSE validated_at END,
		    archived_at = CASE WHEN $1 = 'archivado' THEN $5 ELSE archived_at END,
		    updated_at = $5
		WHERE id = $6
	`, to, revPtr, strings.TrimSpace(reviewNotes), revAtPtr, now, versionID)
	if err != nil {
		return nil, err
	}
	return r.GetGuideVersionByID(versionID)
}

func (r *PostgresFieldServiceRepository) LinkGuideVersionToWorkOrder(workOrderID int64, guideVersionID int64, linkedBy int64) (*models.TicketGuideLink, error) {
	v, err := r.GetGuideVersionByID(guideVersionID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	_, err = r.db.Exec(`
		INSERT INTO ticket_guide_links (work_order_id, guide_id, guide_version_id, linked_by, linked_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (work_order_id, guide_version_id) DO NOTHING
	`, workOrderID, v.GuideID, guideVersionID, linkedBy, now)
	if err != nil {
		return nil, err
	}
	links, err := r.ListTicketGuides(workOrderID)
	if err != nil {
		return nil, err
	}
	for i := range links {
		if links[i].GuideVersionID == guideVersionID {
			return &links[i], nil
		}
	}
	return nil, ErrNotFound
}

func (r *PostgresFieldServiceRepository) ListTicketGuides(workOrderID int64) ([]models.TicketGuideLink, error) {
	rows, err := r.db.Query(`
		SELECT l.id, l.work_order_id, l.guide_id, l.guide_version_id,
		       COALESCE(g.reference_code, ''), v.revision, v.status,
		       COALESCE(g.manufacturer, ''), COALESCE(g.model, ''), COALESCE(g.subsystem, ''),
		       COALESCE(g.symptom, ''), COALESCE(v.manual_reference, ''),
		       l.linked_by, COALESCE(u.full_name, ''), l.linked_at, v.steps_json
		FROM ticket_guide_links l
		JOIN guide_versions v ON v.id = l.guide_version_id
		JOIN technical_guides g ON g.id = l.guide_id
		LEFT JOIN users u ON u.id = l.linked_by
		WHERE l.work_order_id = $1
		ORDER BY l.id ASC
	`, workOrderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.TicketGuideLink{}
	for rows.Next() {
		var l models.TicketGuideLink
		var stepsBytes []byte
		if err := rows.Scan(
			&l.ID, &l.WorkOrderID, &l.GuideID, &l.GuideVersionID,
			&l.ReferenceCode, &l.Revision, &l.GuideStatus,
			&l.Manufacturer, &l.Model, &l.Subsystem,
			&l.Symptom, &l.ManualReference,
			&l.LinkedBy, &l.LinkedByName, &l.LinkedAt, &stepsBytes,
		); err != nil {
			return nil, err
		}
		l.LinkedAt = l.LinkedAt.UTC()
		var defs []models.GuideStepDefinition
		if len(stepsBytes) > 0 {
			_ = json.Unmarshal(stepsBytes, &defs)
		}
		// Cargar resultados registrados
		execMap := map[int]models.TicketGuideStepExecution{}
		sRows, err := r.db.Query(`
			SELECT s.id, s.step_number, s.outcome, COALESCE(s.notes, ''), COALESCE(s.evidence_attachment_id, ''),
			       s.intervention_id, s.recorded_by, COALESCE(u.full_name, ''), s.recorded_at
			FROM ticket_guide_steps s
			LEFT JOIN users u ON u.id = s.recorded_by
			WHERE s.work_order_id = $1 AND s.guide_version_id = $2
		`, workOrderID, l.GuideVersionID)
		if err == nil {
			for sRows.Next() {
				var ex models.TicketGuideStepExecution
				var ivID, recBy sql.NullInt64
				var recAt sql.NullTime
				if err := sRows.Scan(&ex.ID, &ex.StepNumber, &ex.Outcome, &ex.Notes, &ex.EvidenceAttachmentID, &ivID, &recBy, &ex.RecordedByName, &recAt); err == nil {
					if ivID.Valid {
						x := ivID.Int64
						ex.InterventionID = &x
					}
					if recBy.Valid {
						x := recBy.Int64
						ex.RecordedBy = &x
					}
					if recAt.Valid {
						t := recAt.Time.UTC()
						ex.RecordedAt = &t
					}
					execMap[ex.StepNumber] = ex
				}
			}
			sRows.Close()
		}
		steps := make([]models.TicketGuideStepExecution, 0, len(defs))
		for _, def := range defs {
			if ex, ok := execMap[def.StepNumber]; ok {
				ex.WorkOrderID = workOrderID
				ex.GuideVersionID = l.GuideVersionID
				ex.StepTitle = def.Title
				ex.StepInstruction = def.Instruction
				ex.ExpectedResult = def.ExpectedResult
				steps = append(steps, ex)
			} else {
				steps = append(steps, models.TicketGuideStepExecution{
					WorkOrderID:     workOrderID,
					GuideVersionID:  l.GuideVersionID,
					StepNumber:      def.StepNumber,
					StepTitle:       def.Title,
					StepInstruction: def.Instruction,
					ExpectedResult:  def.ExpectedResult,
					Outcome:         "pendiente",
				})
			}
		}
		l.Steps = steps
		out = append(out, l)
	}
	return out, nil
}

func (r *PostgresFieldServiceRepository) RecordTicketGuideStep(workOrderID int64, guideVersionID int64, stepNumber int, outcome string, notes string, evidenceAttID string, interventionID *int64, actorID int64) (*models.TicketGuideStepExecution, error) {
	v, err := r.GetGuideVersionByID(guideVersionID)
	if err != nil {
		return nil, err
	}
	var matchedDef *models.GuideStepDefinition
	for i := range v.Steps {
		if v.Steps[i].StepNumber == stepNumber {
			matchedDef = &v.Steps[i]
			break
		}
	}
	if matchedDef == nil {
		return nil, ErrNotFound
	}
	var linked bool
	_ = r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM ticket_guide_links WHERE work_order_id = $1 AND guide_version_id = $2)`, workOrderID, guideVersionID).Scan(&linked)
	if !linked {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	var id int64
	err = r.db.QueryRow(`
		INSERT INTO ticket_guide_steps (work_order_id, guide_version_id, step_number, outcome, notes, evidence_attachment_id, intervention_id, recorded_by, recorded_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (work_order_id, guide_version_id, step_number)
		DO UPDATE SET outcome = EXCLUDED.outcome, notes = EXCLUDED.notes, evidence_attachment_id = EXCLUDED.evidence_attachment_id,
		              intervention_id = EXCLUDED.intervention_id, recorded_by = EXCLUDED.recorded_by, recorded_at = EXCLUDED.recorded_at
		RETURNING id
	`, workOrderID, guideVersionID, stepNumber, outcome, strings.TrimSpace(notes), strings.TrimSpace(evidenceAttID), interventionID, actorID, now).Scan(&id)
	if err != nil {
		return nil, err
	}
	uid := actorID
	actorName := ""
	if u, err := r.GetUserByID(actorID); err == nil {
		actorName = u.FullName
	}
	return &models.TicketGuideStepExecution{
		ID:                   id,
		WorkOrderID:          workOrderID,
		GuideVersionID:       guideVersionID,
		StepNumber:           stepNumber,
		StepTitle:            matchedDef.Title,
		StepInstruction:      matchedDef.Instruction,
		ExpectedResult:       matchedDef.ExpectedResult,
		Outcome:              outcome,
		Notes:                strings.TrimSpace(notes),
		EvidenceAttachmentID: strings.TrimSpace(evidenceAttID),
		InterventionID:       interventionID,
		RecordedBy:           &uid,
		RecordedByName:       actorName,
		RecordedAt:           &now,
	}, nil
}

func (r *PostgresFieldServiceRepository) HasLinkedGuideOrDraft(workOrderID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM ticket_guide_links WHERE work_order_id = $1)
		    OR EXISTS(SELECT 1 FROM guide_versions WHERE source_work_order_id = $1)
	`, workOrderID).Scan(&exists)
	return exists, err
}
