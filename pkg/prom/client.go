package prom

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/types"
)

type Client struct {
	datasource *model.Datasource
	httpClient *http.Client
}

func NewClient(datasource *model.Datasource) *Client {
	return &Client{
		datasource: datasource,
		httpClient: http.DefaultClient,
	}
}

func (c *Client) Query(ctx context.Context, req types.VirtualPrometheusQueryRequest) (map[string]interface{}, error) {
	values := url.Values{}
	values.Set("query", req.Query)
	if req.Time != "" {
		values.Set("time", req.Time)
	}
	if req.Timeout != "" {
		values.Set("timeout", req.Timeout)
	}
	return c.do(ctx, "/api/v1/query", values)
}

func (c *Client) QueryRange(ctx context.Context, req types.VirtualPrometheusQueryRangeRequest) (map[string]interface{}, error) {
	values := url.Values{}
	values.Set("query", req.Query)
	values.Set("start", req.Start)
	values.Set("end", req.End)
	values.Set("step", req.Step)
	if req.Timeout != "" {
		values.Set("timeout", req.Timeout)
	}
	return c.do(ctx, "/api/v1/query_range", values)
}

func (c *Client) Labels(ctx context.Context, req types.VirtualPrometheusLabelsRequest) (map[string]interface{}, error) {
	values := url.Values{}
	if req.Start != "" {
		values.Set("start", req.Start)
	}
	if req.End != "" {
		values.Set("end", req.End)
	}
	return c.do(ctx, "/api/v1/labels", values)
}

func (c *Client) LabelValues(ctx context.Context, req types.VirtualPrometheusLabelValuesRequest) (map[string]interface{}, error) {
	values := url.Values{}
	if req.Start != "" {
		values.Set("start", req.Start)
	}
	if req.End != "" {
		values.Set("end", req.End)
	}
	return c.do(ctx, "/api/v1/label/"+url.PathEscape(req.Label)+"/values", values)
}

func (c *Client) Series(ctx context.Context, req types.VirtualPrometheusSeriesRequest) (map[string]interface{}, error) {
	prom := c.datasource.PrometheusDatasource
	if prom == nil {
		return nil, fmt.Errorf("datasource %d has no prometheus config", c.datasource.ID)
	}

	values := url.Values{}
	for _, match := range req.Matches {
		if strings.TrimSpace(match) == "" {
			continue
		}
		values.Add("match[]", match)
	}
	if req.Start != "" {
		values.Set("start", req.Start)
	}
	if req.End != "" {
		values.Set("end", req.End)
	}
	return c.do(ctx, "/api/v1/series", values)
}

func (c *Client) do(ctx context.Context, path string, values url.Values) (map[string]interface{}, error) {
	prom := c.datasource.PrometheusDatasource
	if prom == nil {
		return nil, fmt.Errorf("datasource %d has no prometheus config", c.datasource.ID)
	}

	u, err := url.Parse(prom.BaseURL)
	if err != nil {
		return nil, err
	}
	u.Path = path
	u.RawQuery = values.Encode()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	start := time.Now()

	switch prom.AuthType {
	case model.PrometheusAuthTypeBasic:
		httpReq.SetBasicAuth(prom.BasicUsername, prom.BasicPassword)
	case model.PrometheusAuthTypeBearer:
		httpReq.Header.Set("Authorization", "Bearer "+prom.BearerToken)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		logging.Errorf("prometheus request failed datasource_id=%d datasource_name=%q url=%q latency=%s err=%v", c.datasource.ID, c.datasource.Name, u.String(), time.Since(start), err)
		return nil, err
	}
	defer resp.Body.Close()
	logging.Debugf("prometheus request datasource_id=%d datasource_name=%q url=%q status=%d latency=%s", c.datasource.ID, c.datasource.Name, u.String(), resp.StatusCode, time.Since(start))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("prometheus returned status %d", resp.StatusCode)
	}

	var payload map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload, nil
}
