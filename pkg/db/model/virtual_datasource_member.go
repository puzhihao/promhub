package model

import "time"

func init() {
	register(&VirtualDatasourceMember{})
}

type VirtualDatasourceMember struct {
	ID                  uint64 `gorm:"primaryKey"`
	VirtualDatasourceID uint64 `gorm:"not null;uniqueIndex:uk_virtual_member;index"`
	DatasourceID        uint64 `gorm:"not null;uniqueIndex:uk_virtual_member;index"`
	Weight              int    `gorm:"not null;default:100"`
	Priority            int    `gorm:"not null;default:0;index"`
	Enabled             bool   `gorm:"not null;default:true;index"`
	ExtraLabels         string `gorm:"type:text"`
	CreatedAt           time.Time
	UpdatedAt           time.Time

	VirtualDatasource *VirtualDatasource `gorm:"foreignKey:VirtualDatasourceID;references:ID"`
	Datasource        *Datasource        `gorm:"foreignKey:DatasourceID;references:ID"`
}
