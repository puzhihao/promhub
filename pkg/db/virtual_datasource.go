package db

import (
	"context"
	"errors"

	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/types"
	"gorm.io/gorm"
)

type VirtualDatasourceInterface interface {
	CreateByRequest(ctx context.Context, req types.CreateVirtualDatasourceRequest) error
	Create(ctx context.Context, datasource *model.VirtualDatasource, members []*model.VirtualDatasourceMember) error
	Get(ctx context.Context, id uint64) (*model.VirtualDatasource, error)
	List(ctx context.Context, req types.ListVirtualDatasourceRequest) ([]*model.VirtualDatasource, int64, error)
	ListRuleEnabled(ctx context.Context) ([]*model.VirtualDatasource, error)
	Delete(ctx context.Context, id uint64) error
}

func newVirtualDatasource(db *gorm.DB) VirtualDatasourceInterface {
	return &virtualDatasource{db: db}
}

type virtualDatasource struct {
	db *gorm.DB
}

func (v *virtualDatasource) CreateByRequest(ctx context.Context, req types.CreateVirtualDatasourceRequest) error {
	if len(req.Members) == 0 {
		return errors.New("members is required")
	}

	members := make([]*model.VirtualDatasourceMember, 0, len(req.Members))
	seen := make(map[uint64]struct{}, len(req.Members))
	for _, member := range req.Members {
		if member.DatasourceID == 0 {
			return errors.New("member datasource_id is required")
		}
		if _, ok := seen[member.DatasourceID]; ok {
			return errors.New("duplicate datasource_id in members")
		}
		seen[member.DatasourceID] = struct{}{}
		members = append(members, &model.VirtualDatasourceMember{
			DatasourceID: member.DatasourceID,
			Weight:       defaultInt(member.Weight, 100),
			Priority:     member.Priority,
			Enabled:      boolValue(member.Enabled, true),
		})
	}

	virtualDatasource := &model.VirtualDatasource{
		Name:                    req.Name,
		Type:                    req.Type,
		Category:                defaultString(req.Category, model.DatasourceCategoryMetric),
		Description:             req.Description,
		Enabled:                 boolValue(req.Enabled, true),
		RouteMode:               defaultString(req.RouteMode, model.VirtualDatasourceRouteModeBroadcast),
		AuthEnabled:             req.Auth != nil && boolValue(req.Auth.Enabled, false),
		AuthType:                model.VirtualDatasourceAuthTypeNone,
		RuleEnabled:             req.RuleEnabled != nil && boolValue(req.RuleEnabled, false),
		RuleEvalIntervalSeconds: defaultInt(req.RuleEvalIntervalSeconds, model.DefaultRuleEvalIntervalSeconds),
	}
	if req.Auth != nil {
		virtualDatasource.AuthType = defaultString(req.Auth.Type, model.VirtualDatasourceAuthTypeNone)
		virtualDatasource.AuthUser = req.Auth.Username
		virtualDatasource.AuthPass = req.Auth.Password
	}

	return v.Create(ctx, virtualDatasource, members)
}

func (v *virtualDatasource) Create(ctx context.Context, datasource *model.VirtualDatasource, members []*model.VirtualDatasourceMember) error {
	if len(members) == 0 {
		return errors.New("members is required")
	}

	return v.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		memberIDs := make([]uint64, 0, len(members))
		for _, member := range members {
			memberIDs = append(memberIDs, member.DatasourceID)
		}

		var memberDatasources []*model.Datasource
		if err := tx.Where("id IN ?", memberIDs).Find(&memberDatasources).Error; err != nil {
			return err
		}
		if len(memberDatasources) != len(memberIDs) {
			return errors.New("some member datasource not found")
		}

		for _, memberDatasource := range memberDatasources {
			if memberDatasource.Type != datasource.Type {
				return errors.New("virtual datasource type must match member datasource type")
			}
		}

		if err := tx.Create(datasource).Error; err != nil {
			return err
		}

		for _, member := range members {
			member.VirtualDatasourceID = datasource.ID
		}

		if err := tx.Create(&members).Error; err != nil {
			return err
		}

		logging.Infof("virtual datasource created id=%d name=%q type=%q members=%d auth_enabled=%t", datasource.ID, datasource.Name, datasource.Type, len(members), datasource.AuthEnabled)
		return nil
	})
}

func (v *virtualDatasource) Get(ctx context.Context, id uint64) (*model.VirtualDatasource, error) {
	var virtualDatasource model.VirtualDatasource
	err := v.db.WithContext(ctx).
		Preload("Members").
		Preload("Members.Datasource").
		Preload("Members.Datasource.PrometheusDatasource").
		First(&virtualDatasource, id).Error
	if err != nil {
		return nil, err
	}
	logging.Debugf("virtual datasource loaded id=%d name=%q type=%q members=%d auth_enabled=%t", virtualDatasource.ID, virtualDatasource.Name, virtualDatasource.Type, len(virtualDatasource.Members), virtualDatasource.AuthEnabled)
	return &virtualDatasource, nil
}

func (v *virtualDatasource) List(ctx context.Context, req types.ListVirtualDatasourceRequest) ([]*model.VirtualDatasource, int64, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	var virtualDatasources []*model.VirtualDatasource
	var total int64

	query := v.db.WithContext(ctx).Model(&model.VirtualDatasource{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Preload("Members").
		Preload("Members.Datasource").
		Preload("Members.Datasource.PrometheusDatasource").
		Order("id desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&virtualDatasources).Error
	if err != nil {
		return nil, 0, err
	}

	logging.Debugf("virtual datasource listed page=%d page_size=%d total=%d count=%d", page, pageSize, total, len(virtualDatasources))
	return virtualDatasources, total, nil
}

func (v *virtualDatasource) Delete(ctx context.Context, id uint64) error {
	return v.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var virtualDatasource model.VirtualDatasource
		if err := tx.First(&virtualDatasource, id).Error; err != nil {
			return err
		}

		var ruleIDs []uint64
		if err := tx.Model(&model.AlertRule{}).Where("virtual_datasource_id = ?", virtualDatasource.ID).Pluck("id", &ruleIDs).Error; err != nil {
			return err
		}
		if len(ruleIDs) > 0 {
			if err := tx.Where("rule_id IN ?", ruleIDs).Delete(&model.AlertInstance{}).Error; err != nil {
				return err
			}
			if err := tx.Where("rule_id IN ?", ruleIDs).Delete(&model.AlertEvent{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", ruleIDs).Delete(&model.AlertRule{}).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("virtual_datasource_id = ?", virtualDatasource.ID).Delete(&model.VirtualDatasourceAlertReceiver{}).Error; err != nil {
			return err
		}

		if err := tx.Where("virtual_datasource_id = ?", virtualDatasource.ID).Delete(&model.VirtualDatasourceMember{}).Error; err != nil {
			return err
		}

		if err := tx.Unscoped().Delete(&virtualDatasource).Error; err != nil {
			return err
		}

		logging.Infof("virtual datasource deleted id=%d name=%q type=%q", virtualDatasource.ID, virtualDatasource.Name, virtualDatasource.Type)
		return nil
	})
}

func (v *virtualDatasource) ListRuleEnabled(ctx context.Context) ([]*model.VirtualDatasource, error) {
	var virtualDatasources []*model.VirtualDatasource
	err := v.db.WithContext(ctx).
		Where("enabled = ? AND rule_enabled = ?", true, true).
		Order("id asc").
		Find(&virtualDatasources).Error
	return virtualDatasources, err
}

func boolValue(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}

func defaultString(v string, def string) string {
	if v == "" {
		return def
	}
	return v
}

func defaultInt(v int, def int) int {
	if v == 0 {
		return def
	}
	return v
}
