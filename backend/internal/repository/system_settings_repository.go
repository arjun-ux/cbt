package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lms-backend/internal/database"
	"lms-backend/internal/models"
)

type SystemSettingsRepository struct {
	db        *database.DB
	uploadDir string
}

func NewSystemSettingsRepository(db *database.DB, uploadDir string) *SystemSettingsRepository {
	return &SystemSettingsRepository{
		db:        db,
		uploadDir: uploadDir,
	}
}

func (r *SystemSettingsRepository) GetSettings(ctx context.Context) (*models.SystemSettings, error) {
	query := `
		SELECT id, school_name, parent_entity, npsn, accreditation, address, subdistrict,
		       city, province, postal_code, phone, email, website, logo_url,
		       principal_name, principal_nip, exam_committee_name, exam_committee_nip, city_sign,
		       app_name, app_slogan, COALESCE(extra_config, '{}'), created_at, updated_at
		FROM system_settings
		WHERE id = 'default'
		LIMIT 1;
	`

	var s models.SystemSettings
	var extraCfgStr string
	err := r.db.Pool.QueryRow(ctx, query).Scan(
		&s.ID, &s.SchoolName, &s.ParentEntity, &s.NPSN, &s.Accreditation, &s.Address, &s.Subdistrict,
		&s.City, &s.Province, &s.PostalCode, &s.Phone, &s.Email, &s.Website, &s.LogoURL,
		&s.PrincipalName, &s.PrincipalNIP, &s.ExamCommitteeName, &s.ExamCommitteeNIP, &s.CitySign,
		&s.AppName, &s.AppSlogan, &extraCfgStr, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get system settings: %w", err)
	}
	s.ExtraConfig = json.RawMessage(extraCfgStr)

	return &s, nil
}

func (r *SystemSettingsRepository) UpdateSettings(ctx context.Context, req *models.UpdateSystemSettingsRequest) (*models.SystemSettings, error) {
	// Ambil logo lama sebelum diperbarui untuk pembersihan berkas jika diganti atau dihapus
	var oldLogo string
	_ = r.db.Pool.QueryRow(ctx, "SELECT logo_url FROM system_settings WHERE id = 'default'").Scan(&oldLogo)

	query := `
		INSERT INTO system_settings (
			id, school_name, parent_entity, npsn, accreditation, address, subdistrict,
			city, province, postal_code, phone, email, website, logo_url,
			principal_name, principal_nip, exam_committee_name, exam_committee_nip, city_sign,
			app_name, app_slogan, extra_config, updated_at
		) VALUES (
			'default', $1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, $20, COALESCE($21, '{}'), $22
		)
		ON CONFLICT (id) DO UPDATE SET
			school_name = EXCLUDED.school_name,
			parent_entity = EXCLUDED.parent_entity,
			npsn = EXCLUDED.npsn,
			accreditation = EXCLUDED.accreditation,
			address = EXCLUDED.address,
			subdistrict = EXCLUDED.subdistrict,
			city = EXCLUDED.city,
			province = EXCLUDED.province,
			postal_code = EXCLUDED.postal_code,
			phone = EXCLUDED.phone,
			email = EXCLUDED.email,
			website = EXCLUDED.website,
			logo_url = EXCLUDED.logo_url,
			principal_name = EXCLUDED.principal_name,
			principal_nip = EXCLUDED.principal_nip,
			exam_committee_name = EXCLUDED.exam_committee_name,
			exam_committee_nip = EXCLUDED.exam_committee_nip,
			city_sign = EXCLUDED.city_sign,
			app_name = EXCLUDED.app_name,
			app_slogan = EXCLUDED.app_slogan,
			extra_config = EXCLUDED.extra_config,
			updated_at = EXCLUDED.updated_at
		RETURNING id, school_name, parent_entity, npsn, accreditation, address, subdistrict,
		          city, province, postal_code, phone, email, website, logo_url,
		          principal_name, principal_nip, exam_committee_name, exam_committee_nip, city_sign,
		          app_name, app_slogan, COALESCE(extra_config, '{}'), created_at, updated_at;
	`

	extraCfg := req.ExtraConfig
	if len(extraCfg) == 0 {
		extraCfg = []byte("{}")
	}

	var s models.SystemSettings
	var extraCfgStr string
	err := r.db.Pool.QueryRow(ctx, query,
		req.SchoolName, req.ParentEntity, req.NPSN, req.Accreditation, req.Address, req.Subdistrict,
		req.City, req.Province, req.PostalCode, req.Phone, req.Email, req.Website, req.LogoURL,
		req.PrincipalName, req.PrincipalNIP, req.ExamCommitteeName, req.ExamCommitteeNIP, req.CitySign,
		req.AppName, req.AppSlogan, extraCfg, time.Now().UTC(),
	).Scan(
		&s.ID, &s.SchoolName, &s.ParentEntity, &s.NPSN, &s.Accreditation, &s.Address, &s.Subdistrict,
		&s.City, &s.Province, &s.PostalCode, &s.Phone, &s.Email, &s.Website, &s.LogoURL,
		&s.PrincipalName, &s.PrincipalNIP, &s.ExamCommitteeName, &s.ExamCommitteeNIP, &s.CitySign,
		&s.AppName, &s.AppSlogan, &extraCfgStr, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update system settings: %w", err)
	}
	s.ExtraConfig = json.RawMessage(extraCfgStr)

	// Bersihkan berkas logo lama dari direktori server jika logo diganti atau dikosongkan
	if oldLogo != "" && oldLogo != s.LogoURL && strings.HasPrefix(oldLogo, "/uploads/") && r.uploadDir != "" {
		relPath := strings.TrimPrefix(oldLogo, "/uploads/")
		cleanRelPath := filepath.Clean(relPath)
		if !strings.HasPrefix(cleanRelPath, "..") {
			fullPath := filepath.Join(r.uploadDir, cleanRelPath)
			if err := os.Remove(fullPath); err == nil {
				log.Printf("[CLEANUP] Berkas logo lama berhasil dihapus: %s", fullPath)
			} else if !os.IsNotExist(err) {
				log.Printf("[WARNING] Gagal menghapus berkas logo lama (%s): %v", fullPath, err)
			}
		}
	}

	return &s, nil
}
