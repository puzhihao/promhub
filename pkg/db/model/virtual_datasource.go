package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	VirtualDatasourceRouteModeBroadcast = "broadcast"
	VirtualDatasourceRouteModeFailover  = "failover"
	VirtualDatasourceRouteModeBalance   = "loadbalance"

	VirtualDatasourceAuthTypeNone  = "none"
	VirtualDatasourceAuthTypeBasic = "basic"

	DefaultRuleEvalIntervalSeconds = 30
)

func init() {
	register(&VirtualDatasource{})
}

type VirtualDatasource struct {
	ID                      uint64 `gorm:"primaryKey"`
	Name                    string `gorm:"size:64;not null;uniqueIndex:uk_name_type"`
	Type                    string `gorm:"size:32;not null;uniqueIndex:uk_name_type;index"`
	Category                string `gorm:"size:32;not null"`
	Description             string `gorm:"size:255"`
	Enabled                 bool   `gorm:"not null;default:true;index"`
	RouteMode               string `gorm:"size:32;not null;default:broadcast"`
	AuthEnabled             bool   `gorm:"not null;default:false"`
	AuthType                string `gorm:"size:16;not null;default:none"`
	AuthUser                string `gorm:"size:128"`
	AuthPass                string `gorm:"size:255" json:"-"`
	RuleEnabled             bool   `gorm:"not null;default:false;index"`
	RuleEvalIntervalSeconds int    `gorm:"not null;default:30"`
	CreatedAt               time.Time
	UpdatedAt               time.Time
	DeletedAt               gorm.DeletedAt `gorm:"index"`

	Members []*VirtualDatasourceMember `gorm:"foreignKey:VirtualDatasourceID;references:ID"`
}
