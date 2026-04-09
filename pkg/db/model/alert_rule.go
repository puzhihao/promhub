package model

import "time"

const (
	AlertStateInactive = "inactive"
	AlertStatePending  = "pending"
	AlertStateFiring   = "firing"

	AlertEventPending  = "pending"
	AlertEventFiring   = "firing"
	AlertEventResolved = "resolved"
)

func init() {
	register(&AlertRule{}, &AlertInstance{}, &AlertEvent{})
}

type AlertRule struct {
	ID                  uint64 `gorm:"primaryKey"`
	VirtualDatasourceID uint64 `gorm:"not null;index"`
	Alert               string `gorm:"size:255;not null"`
	Expr                string `gorm:"type:text;not null"`
	ForSeconds          int    `gorm:"not null;default:0"`
	LabelsJSON          string `gorm:"type:text"`
	AnnotationsJSON     string `gorm:"type:text"`
	Enabled             bool   `gorm:"not null;default:true;index"`
	CreatedAt           time.Time
	UpdatedAt           time.Time

	VirtualDatasource *VirtualDatasource `gorm:"foreignKey:VirtualDatasourceID;references:ID"`
}

type AlertInstance struct {
	ID              uint64 `gorm:"primaryKey"`
	RuleID          uint64 `gorm:"not null;index:idx_rule_fingerprint,unique"`
	Fingerprint     string `gorm:"size:128;not null;index:idx_rule_fingerprint,unique"`
	LabelsJSON      string `gorm:"type:text"`
	AnnotationsJSON string `gorm:"type:text"`
	State           string `gorm:"size:16;not null;default:inactive;index"`
	Value           string `gorm:"size:64"`
	ActiveAt        *time.Time
	FiringAt        *time.Time
	ResolvedAt      *time.Time
	LastEvalAt      *time.Time
	LastError       string `gorm:"size:255"`
	CreatedAt       time.Time
	UpdatedAt       time.Time

	Rule *AlertRule `gorm:"foreignKey:RuleID;references:ID"`
}

type AlertEvent struct {
	ID              uint64 `gorm:"primaryKey"`
	RuleID          uint64 `gorm:"not null;index"`
	Fingerprint     string `gorm:"size:128;not null;index"`
	EventType       string `gorm:"size:16;not null;index"`
	LabelsJSON      string `gorm:"type:text"`
	AnnotationsJSON string `gorm:"type:text"`
	Value           string `gorm:"size:64"`
	CreatedAt       time.Time

	Rule *AlertRule `gorm:"foreignKey:RuleID;references:ID"`
}
