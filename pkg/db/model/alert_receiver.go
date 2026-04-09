package model

import "time"

const (
	AlertReceiverTypeWebhook  = "webhook"
	AlertReceiverTypeWeCom    = "wecom"
	AlertReceiverTypeDingTalk = "dingtalk"

	AlertReceiverMessageTypeText     = "text"
	AlertReceiverMessageTypeMarkdown = "markdown"
)

func init() {
	register(&AlertReceiver{}, &VirtualDatasourceAlertReceiver{})
}

type AlertReceiver struct {
	ID                  uint64 `gorm:"primaryKey"`
	Name                string `gorm:"size:128;not null;uniqueIndex"`
	Type                string `gorm:"size:32;not null;index"`
	Enabled             bool   `gorm:"not null;default:true;index"`
	WebhookURL          string `gorm:"size:1024"`
	Secret              string `gorm:"size:512"`
	SendResolved        bool   `gorm:"not null;default:true"`
	TimeoutSeconds      int    `gorm:"not null;default:10"`
	MessageType         string `gorm:"size:32;not null;default:markdown"`
	MentionedList       string `gorm:"type:text"`
	MentionedMobileList string `gorm:"type:text"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type VirtualDatasourceAlertReceiver struct {
	ID                  uint64 `gorm:"primaryKey"`
	VirtualDatasourceID uint64 `gorm:"not null;uniqueIndex:uk_virtual_receiver;index"`
	AlertReceiverID     uint64 `gorm:"not null;uniqueIndex:uk_virtual_receiver;index"`
	CreatedAt           time.Time
	UpdatedAt           time.Time

	VirtualDatasource *VirtualDatasource `gorm:"foreignKey:VirtualDatasourceID;references:ID"`
	AlertReceiver     *AlertReceiver     `gorm:"foreignKey:AlertReceiverID;references:ID"`
}
