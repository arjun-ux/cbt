package models

import (
	"encoding/json"
	"time"
)

type SystemSettings struct {
	ID                string          `json:"id"`
	SchoolName        string          `json:"school_name"`
	ParentEntity      string          `json:"parent_entity"`
	NPSN              string          `json:"npsn"`
	Accreditation     string          `json:"accreditation"`
	Address           string          `json:"address"`
	Subdistrict       string          `json:"subdistrict"`
	City              string          `json:"city"`
	Province          string          `json:"province"`
	PostalCode        string          `json:"postal_code"`
	Phone             string          `json:"phone"`
	Email             string          `json:"email"`
	Website           string          `json:"website"`
	LogoURL           string          `json:"logo_url"`
	PrincipalName     string          `json:"principal_name"`
	PrincipalNIP      string          `json:"principal_nip"`
	ExamCommitteeName string          `json:"exam_committee_name"`
	ExamCommitteeNIP  string          `json:"exam_committee_nip"`
	CitySign          string          `json:"city_sign"`
	AppName           string          `json:"app_name"`
	AppSlogan         string          `json:"app_slogan"`
	ExtraConfig       json.RawMessage `json:"extra_config,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type UpdateSystemSettingsRequest struct {
	SchoolName        string          `json:"school_name"`
	ParentEntity      string          `json:"parent_entity"`
	NPSN              string          `json:"npsn"`
	Accreditation     string          `json:"accreditation"`
	Address           string          `json:"address"`
	Subdistrict       string          `json:"subdistrict"`
	City              string          `json:"city"`
	Province          string          `json:"province"`
	PostalCode        string          `json:"postal_code"`
	Phone             string          `json:"phone"`
	Email             string          `json:"email"`
	Website           string          `json:"website"`
	LogoURL           string          `json:"logo_url"`
	PrincipalName     string          `json:"principal_name"`
	PrincipalNIP      string          `json:"principal_nip"`
	ExamCommitteeName string          `json:"exam_committee_name"`
	ExamCommitteeNIP  string          `json:"exam_committee_nip"`
	CitySign          string          `json:"city_sign"`
	AppName           string          `json:"app_name"`
	AppSlogan         string          `json:"app_slogan"`
	ExtraConfig       json.RawMessage `json:"extra_config,omitempty"`
}
