package model

import "time"

const (
	PrometheusAccessModeProxy = "proxy"

	PrometheusHTTPMethodGet = "GET"

	PrometheusAuthTypeNone   = "none"
	PrometheusAuthTypeBasic  = "basic"
	PrometheusAuthTypeBearer = "bearer"

	HealthStatusUnknown = "unknown"
	HealthStatusUp      = "up"
	HealthStatusDown    = "down"
)

func init() {
	register(&PrometheusDatasource{})
}

type PrometheusDatasource struct {
	ID               uint64 `gorm:"primaryKey"`
	DatasourceID     uint64 `gorm:"not null;uniqueIndex"`
	BaseURL          string `gorm:"size:255;not null"`
	AccessMode       string `gorm:"size:16;not null;default:proxy"`
	HTTPMethod       string `gorm:"size:8;not null;default:GET"`
	TimeoutSeconds   int    `gorm:"not null;default:30"`
	AuthType         string `gorm:"size:16;not null;default:none"`
	BasicUsername    string `gorm:"size:128"`
	BasicPassword    string `gorm:"size:255"`
	BearerToken      string `gorm:"size:512"`
	TLSEnabled       bool   `gorm:"not null;default:false"`
	TLSSkipVerify    bool   `gorm:"not null;default:false"`
	CACert           string `gorm:"type:text"`
	ClientCert       string `gorm:"type:text"`
	ClientKey        string `gorm:"type:text"`
	PromVersion      string `gorm:"size:32"`
	LastHealthStatus string `gorm:"size:16;not null;default:unknown;index"`
	LastHealthError  string `gorm:"size:255"`
	LastCheckedAt    *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time

	Datasource *Datasource `gorm:"foreignKey:DatasourceID;references:ID"`
}
