package prom

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/types"
)

type VirtualService struct {
	factory db.ShareDaoFactory
}

func NewVirtualService(factory db.ShareDaoFactory) *VirtualService {
	return &VirtualService{factory: factory}
}

func (s *VirtualService) Query(ctx context.Context, req types.VirtualPrometheusQueryRequest) (map[string]interface{}, error) {
	start := time.Now()
	results, err := s.queryMembers(ctx, req.ID, func(ctx context.Context, datasource *model.Datasource) (map[string]interface{}, error) {
		payload, err := NewClient(datasource).Query(ctx, req)
		if err != nil {
			return nil, err
		}
		injectSourceLabel(payload, datasource.Name)
		return payload, nil
	})
	if err != nil {
		return nil, err
	}
	logging.Debugf("virtual datasource query datasource_id=%d members=%d latency=%s", req.ID, len(results), time.Since(start))
	return mergeVectorLikeResults(results)
}

func (s *VirtualService) QueryRange(ctx context.Context, req types.VirtualPrometheusQueryRangeRequest) (map[string]interface{}, error) {
	start := time.Now()
	results, err := s.queryMembers(ctx, req.ID, func(ctx context.Context, datasource *model.Datasource) (map[string]interface{}, error) {
		payload, err := NewClient(datasource).QueryRange(ctx, req)
		if err != nil {
			return nil, err
		}
		injectSourceLabel(payload, datasource.Name)
		return payload, nil
	})
	if err != nil {
		return nil, err
	}
	logging.Debugf("virtual datasource query_range datasource_id=%d members=%d latency=%s", req.ID, len(results), time.Since(start))
	return mergeVectorLikeResults(results)
}

func (s *VirtualService) Labels(ctx context.Context, req types.VirtualPrometheusLabelsRequest) (map[string]interface{}, error) {
	start := time.Now()
	results, err := s.queryMembers(ctx, req.ID, func(ctx context.Context, datasource *model.Datasource) (map[string]interface{}, error) {
		return NewClient(datasource).Labels(ctx, req)
	})
	if err != nil {
		return nil, err
	}
	logging.Debugf("virtual datasource labels datasource_id=%d members=%d latency=%s", req.ID, len(results), time.Since(start))
	return mergeStringArrayResults(results)
}

func (s *VirtualService) LabelValues(ctx context.Context, req types.VirtualPrometheusLabelValuesRequest) (map[string]interface{}, error) {
	start := time.Now()
	results, err := s.queryMembers(ctx, req.ID, func(ctx context.Context, datasource *model.Datasource) (map[string]interface{}, error) {
		return NewClient(datasource).LabelValues(ctx, req)
	})
	if err != nil {
		return nil, err
	}
	logging.Debugf("virtual datasource label_values datasource_id=%d label=%q members=%d latency=%s", req.ID, req.Label, len(results), time.Since(start))
	return mergeStringArrayResults(results)
}

func (s *VirtualService) BuildInfo(ctx context.Context, id uint64) (map[string]interface{}, error) {
	_, err := s.getVirtualDatasource(ctx, id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"version":   "2.55.0",
			"revision":  "",
			"branch":    "",
			"buildUser": "promhub",
			"buildDate": "",
			"goVersion": "go1.25.0",
		},
	}, nil
}

func (s *VirtualService) queryMembers(ctx context.Context, id uint64, fn func(context.Context, *model.Datasource) (map[string]interface{}, error)) ([]map[string]interface{}, error) {
	virtualDatasource, err := s.getVirtualDatasource(ctx, id)
	if err != nil {
		return nil, err
	}

	enabledMembers := make([]*model.VirtualDatasourceMember, 0, len(virtualDatasource.Members))
	for _, member := range virtualDatasource.Members {
		if member == nil || !member.Enabled {
			continue
		}
		if member.Datasource == nil {
			return nil, fmt.Errorf("virtual datasource member %d references a missing datasource", member.ID)
		}
		if member.Datasource.PrometheusDatasource == nil {
			return nil, fmt.Errorf("datasource %d has no prometheus config", member.DatasourceID)
		}
		enabledMembers = append(enabledMembers, member)
	}
	if len(enabledMembers) == 0 {
		return nil, errors.New("virtual datasource has no enabled members")
	}

	type queryResult struct {
		payload map[string]interface{}
		err     error
	}

	results := make(chan queryResult, len(enabledMembers))
	var wg sync.WaitGroup

	for _, member := range enabledMembers {
		wg.Add(1)
		go func(member *model.VirtualDatasourceMember) {
			defer wg.Done()
			payload, err := fn(ctx, member.Datasource)
			if err != nil {
				results <- queryResult{err: err}
				return
			}
			results <- queryResult{payload: payload}
		}(member)
	}

	wg.Wait()
	close(results)

	payloads := make([]map[string]interface{}, 0, len(enabledMembers))
	for result := range results {
		if result.err != nil {
			return nil, result.err
		}
		payloads = append(payloads, result.payload)
	}

	return payloads, nil
}

func (s *VirtualService) getVirtualDatasource(ctx context.Context, id uint64) (*model.VirtualDatasource, error) {
	virtualDatasource, err := s.factory.VirtualDatasource().Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if virtualDatasource.Type != model.DatasourceTypePrometheus {
		return nil, errors.New("virtual datasource type is not prometheus")
	}
	if len(virtualDatasource.Members) == 0 {
		return nil, errors.New("virtual datasource has no members")
	}
	return virtualDatasource, nil
}

func mergeVectorLikeResults(results []map[string]interface{}) (map[string]interface{}, error) {
	merged := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"resultType": "",
			"result":     make([]interface{}, 0),
		},
	}

	resultType := ""
	for _, payload := range results {
		status, _ := payload["status"].(string)
		if status != "success" {
			return nil, fmt.Errorf("prometheus query failed: %v", payload["error"])
		}

		data, ok := payload["data"].(map[string]interface{})
		if !ok {
			return nil, errors.New("invalid prometheus response data")
		}

		currentType, _ := data["resultType"].(string)
		if resultType == "" {
			resultType = currentType
			merged["data"].(map[string]interface{})["resultType"] = currentType
		} else if currentType != resultType {
			return nil, errors.New("mixed prometheus result types are not supported")
		}

		items, ok := data["result"].([]interface{})
		if !ok {
			return nil, errors.New("invalid prometheus response result")
		}
		mergedItems := merged["data"].(map[string]interface{})["result"].([]interface{})
		merged["data"].(map[string]interface{})["result"] = append(mergedItems, items...)
	}

	return merged, nil
}

func mergeStringArrayResults(results []map[string]interface{}) (map[string]interface{}, error) {
	merged := map[string]interface{}{
		"status": "success",
		"data":   make([]interface{}, 0),
	}

	seen := map[string]struct{}{}
	items := make([]interface{}, 0)
	for _, payload := range results {
		status, _ := payload["status"].(string)
		if status != "success" {
			return nil, fmt.Errorf("prometheus query failed: %v", payload["error"])
		}
		data, ok := payload["data"].([]interface{})
		if !ok {
			return nil, errors.New("invalid prometheus response data")
		}
		for _, item := range data {
			value, ok := item.(string)
			if !ok {
				continue
			}
			if _, exists := seen[value]; exists {
				continue
			}
			seen[value] = struct{}{}
			items = append(items, value)
		}
	}
	merged["data"] = items
	return merged, nil
}

func mergeSeriesResults(results []map[string]interface{}) (map[string]interface{}, error) {
	merged := map[string]interface{}{
		"status": "success",
		"data":   make([]interface{}, 0),
	}
	items := make([]interface{}, 0)
	for _, payload := range results {
		status, _ := payload["status"].(string)
		if status != "success" {
			return nil, fmt.Errorf("prometheus query failed: %v", payload["error"])
		}
		data, ok := payload["data"].([]interface{})
		if !ok {
			return nil, errors.New("invalid prometheus response data")
		}
		items = append(items, data...)
	}
	merged["data"] = items
	return merged, nil
}

func injectSourceLabel(payload map[string]interface{}, source string) {
	data, ok := payload["data"].(map[string]interface{})
	if !ok {
		return
	}
	items, ok := data["result"].([]interface{})
	if !ok {
		return
	}
	for _, item := range items {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		metric, ok := entry["metric"].(map[string]interface{})
		if !ok {
			continue
		}
		metric["promhub_source"] = source
	}
}

func injectSourceLabelToSeries(payload map[string]interface{}, source string) {
	data, ok := payload["data"].([]interface{})
	if !ok {
		return
	}
	for _, item := range data {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		entry["promhub_source"] = source
	}
}
