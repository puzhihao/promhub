package db

import (
	"context"

	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
	"gorm.io/gorm"
)

type AlertRuleInterface interface {
	CreateRule(ctx context.Context, rule *model.AlertRule) error
	GetRule(ctx context.Context, id uint64) (*model.AlertRule, error)
	ListRules(ctx context.Context, virtualDatasourceID uint64, page, pageSize int) ([]*model.AlertRule, int64, error)
	ListEnabledRulesByVirtualDatasource(ctx context.Context, virtualDatasourceID uint64) ([]*model.AlertRule, error)
	DeleteRule(ctx context.Context, id uint64) error
	ListInstancesByRuleIDs(ctx context.Context, ruleIDs []uint64) ([]*model.AlertInstance, error)
	SaveInstance(ctx context.Context, instance *model.AlertInstance) error
	ListAlerts(ctx context.Context, virtualDatasourceID uint64, state string, page, pageSize int) ([]*model.AlertInstance, int64, error)
	CreateEvent(ctx context.Context, event *model.AlertEvent) error
}

func newAlertRule(db *gorm.DB) AlertRuleInterface {
	return &alertRule{db: db}
}

type alertRule struct {
	db *gorm.DB
}

func (a *alertRule) CreateRule(ctx context.Context, rule *model.AlertRule) error {
	if err := a.db.WithContext(ctx).Create(rule).Error; err != nil {
		return err
	}
	logging.Infof("alert rule created id=%d virtual_datasource_id=%d alert=%q", rule.ID, rule.VirtualDatasourceID, rule.Alert)
	return nil
}

func (a *alertRule) GetRule(ctx context.Context, id uint64) (*model.AlertRule, error) {
	var rule model.AlertRule
	if err := a.db.WithContext(ctx).First(&rule, id).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (a *alertRule) ListRules(ctx context.Context, virtualDatasourceID uint64, page, pageSize int) ([]*model.AlertRule, int64, error) {
	var rules []*model.AlertRule
	var total int64

	query := a.db.WithContext(ctx).Model(&model.AlertRule{})
	if virtualDatasourceID > 0 {
		query = query.Where("virtual_datasource_id = ?", virtualDatasourceID)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rules).Error; err != nil {
		return nil, 0, err
	}
	return rules, total, nil
}

func (a *alertRule) ListEnabledRulesByVirtualDatasource(ctx context.Context, virtualDatasourceID uint64) ([]*model.AlertRule, error) {
	var rules []*model.AlertRule
	err := a.db.WithContext(ctx).
		Where("virtual_datasource_id = ? AND enabled = ?", virtualDatasourceID, true).
		Order("id asc").
		Find(&rules).Error
	return rules, err
}

func (a *alertRule) DeleteRule(ctx context.Context, id uint64) error {
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("rule_id = ?", id).Delete(&model.AlertInstance{}).Error; err != nil {
			return err
		}
		if err := tx.Where("rule_id = ?", id).Delete(&model.AlertEvent{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.AlertRule{}, id).Error
	})
}

func (a *alertRule) ListInstancesByRuleIDs(ctx context.Context, ruleIDs []uint64) ([]*model.AlertInstance, error) {
	if len(ruleIDs) == 0 {
		return []*model.AlertInstance{}, nil
	}
	var instances []*model.AlertInstance
	err := a.db.WithContext(ctx).Where("rule_id IN ?", ruleIDs).Find(&instances).Error
	return instances, err
}

func (a *alertRule) SaveInstance(ctx context.Context, instance *model.AlertInstance) error {
	return a.db.WithContext(ctx).Save(instance).Error
}

func (a *alertRule) ListAlerts(ctx context.Context, virtualDatasourceID uint64, state string, page, pageSize int) ([]*model.AlertInstance, int64, error) {
	var items []*model.AlertInstance
	var total int64

	query := a.db.WithContext(ctx).
		Model(&model.AlertInstance{}).
		Joins("JOIN alert_rules ON alert_rules.id = alert_instances.rule_id")
	if virtualDatasourceID > 0 {
		query = query.Where("alert_rules.virtual_datasource_id = ?", virtualDatasourceID)
	}
	if state != "" {
		query = query.Where("alert_instances.state = ?", state)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.
		Preload("Rule").
		Order("alert_instances.updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (a *alertRule) CreateEvent(ctx context.Context, event *model.AlertEvent) error {
	return a.db.WithContext(ctx).Create(event).Error
}
