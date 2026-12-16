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

func (r *PostgresFieldServiceRepository) CreateWorkOrder(wo *models.WorkOrder) (*models.WorkOrder, error) {
	now := time.Now().UTC()
	code := wo.Code
	if code == "" {
		code = fmt.Sprintf("OT-%d-%s", now.Year(), GenerateSecureID("")[:6])
	}
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO work_orders (code, asset_id, origin, source_log_ref, title, description, fault_code, priority, operational_status, status, primary_assignee_id, backup_assignee_id, external_assignee_id, next_action, due_at, version, idempotency_key, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,1,$16,$17,$18,$18)
		RETURNING id
	`, code, wo.AssetID, wo.Origin, wo.SourceLogRef, wo.Title, wo.Description, wo.FaultCode, wo.Priority,
		wo.OperationalStatus, wo.Status, wo.PrimaryAssigneeID, wo.BackupAssigneeID, wo.ExternalAssigneeID,
		wo.NextAction, wo.DueAt, sqlNullStr(wo.IdempotencyKey), wo.CreatedBy, now).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetWorkOrderByID(id)
}

func (r *PostgresFieldServiceRepository) GetWorkOrderByID(id int64) (*models.WorkOrder, error) {
	var wo models.WorkOrder
	var primaryID, backupID, extID, createdBy sql.NullInt64
	var dueAt, closedAt sql.NullTime
	var idemp sql.NullString
	err := r.db.QueryRow(`
		SELECT id, code, asset_id, origin, source_log_ref, title, description, fault_code, priority,
		       operational_status, status, primary_assignee_id, backup_assignee_id, external_assignee_id,
		       next_action, due_at, version, idempotency_key, created_by, created_at, updated_at, closed_at
		FROM work_orders WHERE id = $1
	`, id).Scan(
		&wo.ID, &wo.Code, &wo.AssetID, &wo.Origin, &wo.SourceLogRef, &wo.Title, &wo.Description,
		&wo.FaultCode, &wo.Priority, &wo.OperationalStatus, &wo.Status, &primaryID, &backupID, &extID,
		&wo.NextAction, &dueAt, &wo.Version, &idemp, &createdBy, &wo.CreatedAt, &wo.UpdatedAt, &closedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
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
	return &wo, nil
}

func (r *PostgresFieldServiceRepository) IsExternalUserAssignedToWorkOrder(workOrderID int64, userID int64) (bool, error) {
	var assigned bool
	err := r.db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM work_orders WHERE id = $1 AND external_assignee_id = $2)
	`, workOrderID, userID).Scan(&assigned)
	return assigned, err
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

func sqlNullStr(s string) sql.NullString {
	if strings.TrimSpace(s) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
