package controller

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/puzhihao/promhub/pkg/alerting"
	"github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/types"
)

type AlertRuleGetter interface {
	AlertRule() AlertRuleInterface
}

type AlertRuleInterface interface {
	Create(ctx context.Context, virtualDatasourceID uint64, req types.CreateAlertRuleRequest) error
	Get(ctx context.Context, id uint64) (*types.AlertRuleView, error)
	List(ctx context.Context, req types.ListAlertRuleRequest) (*types.ListAlertRuleResponse, error)
	Delete(ctx context.Context, id uint64) error
	Evaluate(ctx context.Context, id uint64) error
	ListAlerts(ctx context.Context, req types.ListAlertsRequest) (*types.ListAlertsResponse, error)
}

type AlertRuleController struct {
	factory   db.ShareDaoFactory
	evaluator *alerting.Evaluator
}

func NewAlertRule(factory db.ShareDaoFactory) *AlertRuleController {
	return &AlertRuleController{
		factory:   factory,
		evaluator: alerting.NewEvaluator(factory),
	}
}

func (a *AlertRuleController) Create(ctx context.Context, virtualDatasourceID uint64, req types.CreateAlertRuleRequest) error {
	if virtualDatasourceID == 0 {
		return errors.New("virtual datasource id is required")
	}
	if _, err := a.factory.VirtualDatasource().Get(ctx, virtualDatasourceID); err != nil {
		return err
	}
	labelsJSON, err := json.Marshal(req.Labels)
	if err != nil {
		return err
	}
	annotationsJSON, err := json.Marshal(req.Annotations)
	if err != nil {
		return err
	}
	return a.factory.AlertRule().CreateRule(ctx, &model.AlertRule{
		VirtualDatasourceID: virtualDatasourceID,
		Alert:               req.Alert,
		Expr:                req.Expr,
		ForSeconds:          req.ForSeconds,
		LabelsJSON:          string(labelsJSON),
		AnnotationsJSON:     string(annotationsJSON),
		Enabled:             boolValue(req.Enabled, true),
	})
}

func (a *AlertRuleController) Get(ctx context.Context, id uint64) (*types.AlertRuleView, error) {
	if id == 0 {
		return nil, errors.New("rule id is required")
	}
	rule, err := a.factory.AlertRule().GetRule(ctx, id)
	if err != nil {
		return nil, err
	}
	return toAlertRuleView(rule)
}

func (a *AlertRuleController) List(ctx context.Context, req types.ListAlertRuleRequest) (*types.ListAlertRuleResponse, error) {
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
	rules, total, err := a.factory.AlertRule().ListRules(ctx, req.VirtualDatasourceID, page, pageSize)
	if err != nil {
		return nil, err
	}
	items := make([]*types.AlertRuleView, 0, len(rules))
	for _, rule := range rules {
		item, err := toAlertRuleView(rule)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return &types.ListAlertRuleResponse{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (a *AlertRuleController) Delete(ctx context.Context, id uint64) error {
	if id == 0 {
		return errors.New("rule id is required")
	}
	return a.factory.AlertRule().DeleteRule(ctx, id)
}

func (a *AlertRuleController) Evaluate(ctx context.Context, id uint64) error {
	if id == 0 {
		return errors.New("rule id is required")
	}
	return a.evaluator.EvaluateRule(ctx, id)
}

func (a *AlertRuleController) ListAlerts(ctx context.Context, req types.ListAlertsRequest) (*types.ListAlertsResponse, error) {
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
	instances, total, err := a.factory.AlertRule().ListAlerts(ctx, req.VirtualDatasourceID, req.State, page, pageSize)
	if err != nil {
		return nil, err
	}
	items := make([]*types.AlertInstanceView, 0, len(instances))
	for _, instance := range instances {
		item, err := toAlertInstanceView(instance)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return &types.ListAlertsResponse{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func toAlertRuleView(rule *model.AlertRule) (*types.AlertRuleView, error) {
	labels := map[string]string{}
	annotations := map[string]string{}
	if rule.LabelsJSON != "" {
		if err := json.Unmarshal([]byte(rule.LabelsJSON), &labels); err != nil {
			return nil, err
		}
	}
	if rule.AnnotationsJSON != "" {
		if err := json.Unmarshal([]byte(rule.AnnotationsJSON), &annotations); err != nil {
			return nil, err
		}
	}
	return &types.AlertRuleView{
		ID:                  rule.ID,
		VirtualDatasourceID: rule.VirtualDatasourceID,
		Alert:               rule.Alert,
		Expr:                rule.Expr,
		ForSeconds:          rule.ForSeconds,
		Labels:              labels,
		Annotations:         annotations,
		Enabled:             rule.Enabled,
		CreatedAt:           rule.CreatedAt.Format(time.RFC3339),
		UpdatedAt:           rule.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func toAlertInstanceView(instance *model.AlertInstance) (*types.AlertInstanceView, error) {
	labels := map[string]string{}
	annotations := map[string]string{}
	if instance.LabelsJSON != "" {
		if err := json.Unmarshal([]byte(instance.LabelsJSON), &labels); err != nil {
			return nil, err
		}
	}
	if instance.AnnotationsJSON != "" {
		if err := json.Unmarshal([]byte(instance.AnnotationsJSON), &annotations); err != nil {
			return nil, err
		}
	}
	view := &types.AlertInstanceView{
		ID:          instance.ID,
		RuleID:      instance.RuleID,
		Fingerprint: instance.Fingerprint,
		Labels:      labels,
		Annotations: annotations,
		State:       instance.State,
		Value:       instance.Value,
		LastError:   instance.LastError,
	}
	if instance.Rule != nil {
		view.VirtualDatasourceID = instance.Rule.VirtualDatasourceID
		view.Alert = instance.Rule.Alert
	}
	if instance.ActiveAt != nil {
		view.ActiveAt = instance.ActiveAt.Format(time.RFC3339)
	}
	if instance.FiringAt != nil {
		view.FiringAt = instance.FiringAt.Format(time.RFC3339)
	}
	if instance.ResolvedAt != nil {
		view.ResolvedAt = instance.ResolvedAt.Format(time.RFC3339)
	}
	if instance.LastEvalAt != nil {
		view.LastEvalAt = instance.LastEvalAt.Format(time.RFC3339)
	}
	return view, nil
}
