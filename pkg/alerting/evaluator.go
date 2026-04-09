package alerting

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/prom"
	"github.com/puzhihao/promhub/pkg/types"
)

type Evaluator struct {
	factory  db.ShareDaoFactory
	promSvc  *prom.VirtualService
	notifier *Notifier
}

func NewEvaluator(factory db.ShareDaoFactory) *Evaluator {
	return &Evaluator{
		factory:  factory,
		promSvc:  prom.NewVirtualService(factory),
		notifier: NewNotifier(factory),
	}
}

func (e *Evaluator) EvaluateVirtualDatasource(ctx context.Context, virtualDatasourceID uint64) error {
	virtualDatasource, err := e.factory.VirtualDatasource().Get(ctx, virtualDatasourceID)
	if err != nil {
		return err
	}
	rules, err := e.factory.AlertRule().ListEnabledRulesByVirtualDatasource(ctx, virtualDatasourceID)
	if err != nil {
		return err
	}
	if len(rules) == 0 {
		logging.Debugf("evaluate virtual datasource skipped virtual_datasource_id=%d name=%q reason=no_enabled_rules",
			virtualDatasource.ID, virtualDatasource.Name)
		return nil
	}
	logging.Debugf("evaluate virtual datasource start virtual_datasource_id=%d name=%q rules=%d",
		virtualDatasource.ID, virtualDatasource.Name, len(rules))

	ruleIDs := make([]uint64, 0, len(rules))
	for _, rule := range rules {
		ruleIDs = append(ruleIDs, rule.ID)
	}
	instances, err := e.factory.AlertRule().ListInstancesByRuleIDs(ctx, ruleIDs)
	if err != nil {
		return err
	}

	instancesByRule := make(map[uint64]map[string]*model.AlertInstance, len(rules))
	for _, instance := range instances {
		if instancesByRule[instance.RuleID] == nil {
			instancesByRule[instance.RuleID] = map[string]*model.AlertInstance{}
		}
		instancesByRule[instance.RuleID][instance.Fingerprint] = instance
	}

	for _, rule := range rules {
		if err := e.evaluateRule(ctx, virtualDatasource, rule, instancesByRule[rule.ID]); err != nil {
			logging.Errorf("evaluate alert rule failed rule_id=%d alert=%q err=%v", rule.ID, rule.Alert, err)
		}
	}
	logging.Debugf("evaluate virtual datasource completed virtual_datasource_id=%d name=%q rules=%d",
		virtualDatasource.ID, virtualDatasource.Name, len(rules))
	return nil
}

func (e *Evaluator) EvaluateRule(ctx context.Context, ruleID uint64) error {
	rule, err := e.factory.AlertRule().GetRule(ctx, ruleID)
	if err != nil {
		return err
	}
	virtualDatasource, err := e.factory.VirtualDatasource().Get(ctx, rule.VirtualDatasourceID)
	if err != nil {
		return err
	}
	logging.Debugf("evaluate single rule start rule_id=%d virtual_datasource_id=%d alert=%q expr=%q for_seconds=%d",
		rule.ID, rule.VirtualDatasourceID, rule.Alert, rule.Expr, rule.ForSeconds)
	instances, err := e.factory.AlertRule().ListInstancesByRuleIDs(ctx, []uint64{rule.ID})
	if err != nil {
		return err
	}
	instanceMap := map[string]*model.AlertInstance{}
	for _, instance := range instances {
		instanceMap[instance.Fingerprint] = instance
	}
	err = e.evaluateRule(ctx, virtualDatasource, rule, instanceMap)
	if err != nil {
		return err
	}
	logging.Debugf("evaluate single rule completed rule_id=%d virtual_datasource_id=%d alert=%q existing_instances=%d",
		rule.ID, rule.VirtualDatasourceID, rule.Alert, len(instanceMap))
	return nil
}

func (e *Evaluator) evaluateRule(ctx context.Context, virtualDatasource *model.VirtualDatasource, rule *model.AlertRule, existing map[string]*model.AlertInstance) error {
	if existing == nil {
		existing = map[string]*model.AlertInstance{}
	}
	logging.Debugf("evaluate rule begin rule_id=%d virtual_datasource_id=%d alert=%q expr=%q for_seconds=%d existing_instances=%d",
		rule.ID, virtualDatasource.ID, rule.Alert, rule.Expr, rule.ForSeconds, len(existing))

	now := time.Now()
	payload, err := e.promSvc.Query(ctx, types.VirtualPrometheusQueryRequest{
		ID:    virtualDatasource.ID,
		Query: rule.Expr,
		Time:  now.Format(time.RFC3339),
	})
	if err != nil {
		logging.Errorf("evaluate rule query failed rule_id=%d virtual_datasource_id=%d alert=%q expr=%q err=%v",
			rule.ID, virtualDatasource.ID, rule.Alert, rule.Expr, err)
		for _, instance := range existing {
			instance.LastEvalAt = &now
			instance.LastError = err.Error()
			if saveErr := e.factory.AlertRule().SaveInstance(ctx, instance); saveErr != nil {
				logging.Errorf("save failed alert instance failed rule_id=%d fingerprint=%s err=%v", rule.ID, instance.Fingerprint, saveErr)
			}
		}
		return err
	}

	labelsTemplate, err := decodeJSONStringMap(rule.LabelsJSON)
	if err != nil {
		return err
	}
	annotationsTemplate, err := decodeJSONStringMap(rule.AnnotationsJSON)
	if err != nil {
		return err
	}

	results, err := parsePrometheusResults(payload, rule.Alert)
	if err != nil {
		return err
	}
	logging.Debugf("evaluate rule query result rule_id=%d virtual_datasource_id=%d alert=%q matched_results=%d",
		rule.ID, virtualDatasource.ID, rule.Alert, len(results))
	seen := make(map[string]struct{}, len(results))

	for _, result := range results {
		labels := mergeMaps(result.Labels, labelsTemplate)
		labels["alertname"] = rule.Alert
		annotations := mergeMaps(nil, annotationsTemplate)
		fingerprint := fingerprintFor(rule.ID, labels)
		seen[fingerprint] = struct{}{}

		instance := existing[fingerprint]
		if instance == nil {
			instance = &model.AlertInstance{
				RuleID:          rule.ID,
				Fingerprint:     fingerprint,
				LabelsJSON:      mustEncodeMap(labels),
				AnnotationsJSON: mustEncodeMap(annotations),
				State:           model.AlertStatePending,
				Value:           result.Value,
				ActiveAt:        &now,
				LastEvalAt:      &now,
			}
			if rule.ForSeconds <= 0 {
				instance.State = model.AlertStateFiring
				instance.FiringAt = &now
				logging.Debugf("alert instance firing immediately rule_id=%d alert=%q fingerprint=%s value=%s",
					rule.ID, rule.Alert, fingerprint, result.Value)
				if err := e.createEventAndNotify(ctx, virtualDatasource, rule, instance, model.AlertEventFiring, now); err != nil {
					return err
				}
			} else {
				logging.Debugf("alert instance pending rule_id=%d alert=%q fingerprint=%s value=%s for_seconds=%d",
					rule.ID, rule.Alert, fingerprint, result.Value, rule.ForSeconds)
				if err := e.createEventAndNotify(ctx, virtualDatasource, rule, instance, model.AlertEventPending, now); err != nil {
					return err
				}
			}
		} else {
			instance.LabelsJSON = mustEncodeMap(labels)
			instance.AnnotationsJSON = mustEncodeMap(annotations)
			instance.Value = result.Value
			instance.LastEvalAt = &now
			instance.LastError = ""
			instance.ResolvedAt = nil
			if instance.ActiveAt == nil {
				instance.ActiveAt = &now
			}
			if instance.State == model.AlertStateInactive {
				instance.State = model.AlertStatePending
				instance.ActiveAt = &now
				logging.Debugf("alert instance re-activated rule_id=%d alert=%q fingerprint=%s state=%s",
					rule.ID, rule.Alert, fingerprint, instance.State)
				if rule.ForSeconds > 0 {
					if err := e.createEventAndNotify(ctx, virtualDatasource, rule, instance, model.AlertEventPending, now); err != nil {
						return err
					}
				}
			}
			if instance.State == model.AlertStatePending && rule.ForSeconds <= 0 {
				instance.State = model.AlertStateFiring
				instance.FiringAt = &now
				logging.Debugf("alert instance moved to firing rule_id=%d alert=%q fingerprint=%s reason=no_for",
					rule.ID, rule.Alert, fingerprint)
				if err := e.createEventAndNotify(ctx, virtualDatasource, rule, instance, model.AlertEventFiring, now); err != nil {
					return err
				}
			}
			if instance.State == model.AlertStatePending && rule.ForSeconds > 0 && instance.ActiveAt != nil && now.Sub(*instance.ActiveAt) >= time.Duration(rule.ForSeconds)*time.Second {
				instance.State = model.AlertStateFiring
				if instance.FiringAt == nil {
					instance.FiringAt = &now
				}
				logging.Debugf("alert instance moved to firing rule_id=%d alert=%q fingerprint=%s reason=for_elapsed elapsed=%s",
					rule.ID, rule.Alert, fingerprint, now.Sub(*instance.ActiveAt))
				if err := e.createEventAndNotify(ctx, virtualDatasource, rule, instance, model.AlertEventFiring, now); err != nil {
					return err
				}
			}
		}
		if err := e.factory.AlertRule().SaveInstance(ctx, instance); err != nil {
			return err
		}
	}

	for fingerprint, instance := range existing {
		if _, ok := seen[fingerprint]; ok {
			continue
		}
		if instance.State == model.AlertStateInactive {
			instance.LastEvalAt = &now
			instance.LastError = ""
			if err := e.factory.AlertRule().SaveInstance(ctx, instance); err != nil {
				return err
			}
			continue
		}
		instance.State = model.AlertStateInactive
		instance.LastEvalAt = &now
		instance.LastError = ""
		instance.ResolvedAt = &now
		logging.Debugf("alert instance resolved rule_id=%d alert=%q fingerprint=%s",
			rule.ID, rule.Alert, fingerprint)
		if err := e.factory.AlertRule().SaveInstance(ctx, instance); err != nil {
			return err
		}
		if err := e.createEventAndNotify(ctx, virtualDatasource, rule, instance, model.AlertEventResolved, now); err != nil {
			return err
		}
	}
	logging.Debugf("evaluate rule completed rule_id=%d virtual_datasource_id=%d alert=%q matched_results=%d resolved_candidates=%d",
		rule.ID, virtualDatasource.ID, rule.Alert, len(results), len(existing)-len(seen))
	return nil
}

func (e *Evaluator) createEventAndNotify(ctx context.Context, virtualDatasource *model.VirtualDatasource, rule *model.AlertRule, instance *model.AlertInstance, eventType string, createdAt time.Time) error {
	if err := e.factory.AlertRule().CreateEvent(ctx, &model.AlertEvent{
		RuleID:          rule.ID,
		Fingerprint:     instance.Fingerprint,
		EventType:       eventType,
		LabelsJSON:      instance.LabelsJSON,
		AnnotationsJSON: instance.AnnotationsJSON,
		Value:           instance.Value,
		CreatedAt:       createdAt,
	}); err != nil {
		return err
	}
	e.notifier.NotifyEvent(ctx, virtualDatasource, rule, instance, eventType)
	return nil
}

type evalResult struct {
	Labels map[string]string
	Value  string
}

func parsePrometheusResults(payload map[string]interface{}, alertName string) ([]evalResult, error) {
	status, _ := payload["status"].(string)
	if status != "success" {
		return nil, fmt.Errorf("unexpected prometheus status %q", status)
	}
	data, ok := payload["data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid prometheus payload data")
	}
	resultType, _ := data["resultType"].(string)
	switch resultType {
	case "vector":
		items, ok := data["result"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid vector result")
		}
		results := make([]evalResult, 0, len(items))
		for _, item := range items {
			entry, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			metric := map[string]string{}
			if rawMetric, ok := entry["metric"].(map[string]interface{}); ok {
				for k, v := range rawMetric {
					metric[k] = fmt.Sprint(v)
				}
			}
			metric["alertname"] = alertName
			value, _ := entry["value"].([]interface{})
			currentValue := ""
			if len(value) >= 2 {
				currentValue = fmt.Sprint(value[1])
			}
			results = append(results, evalResult{Labels: metric, Value: currentValue})
		}
		return results, nil
	case "scalar":
		value, ok := data["result"].([]interface{})
		if !ok || len(value) < 2 {
			return nil, fmt.Errorf("invalid scalar result")
		}
		return []evalResult{{
			Labels: map[string]string{"alertname": alertName},
			Value:  fmt.Sprint(value[1]),
		}}, nil
	default:
		return nil, fmt.Errorf("unsupported result type %q", resultType)
	}
}

func mergeMaps(base map[string]string, extra map[string]string) map[string]string {
	result := map[string]string{}
	for k, v := range base {
		result[k] = v
	}
	for k, v := range extra {
		result[k] = v
	}
	return result
}

func fingerprintFor(ruleID uint64, labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var builder strings.Builder
	builder.WriteString(strconv.FormatUint(ruleID, 10))
	for _, key := range keys {
		builder.WriteString("|")
		builder.WriteString(key)
		builder.WriteString("=")
		builder.WriteString(labels[key])
	}
	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:])
}

func decodeJSONStringMap(value string) (map[string]string, error) {
	if strings.TrimSpace(value) == "" {
		return map[string]string{}, nil
	}
	result := map[string]string{}
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func mustEncodeMap(value map[string]string) string {
	if len(value) == 0 {
		return "{}"
	}
	data, _ := json.Marshal(value)
	return string(data)
}
