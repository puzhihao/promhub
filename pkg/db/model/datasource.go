package model

import (
	"time"

	"gorm.io/gorm"
)

func init() {
	register(&Datasource{})
}

const (
	DatasourceTypePrometheus = "prometheus"
	DatasourceCategoryMetric = "metrics"
)

type Datasource struct {
	ID          uint64 `gorm:"primaryKey"`
	Name        string `gorm:"size:64;not null;index:uk_name_type,unique"`
	Type        string `gorm:"size:32;not null;index:uk_name_type,unique"`
	Category    string `gorm:"size:32;not null"`
	Description string `gorm:"size:255"`
	Enabled     bool   `gorm:"not null;default:true;index"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`

	PrometheusDatasource *PrometheusDatasource `gorm:"foreignKey:DatasourceID;references:ID"`
}
