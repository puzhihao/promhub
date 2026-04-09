package router

import (
	"github.com/gin-gonic/gin"
	"github.com/puzhihao/promhub/api/httputils"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/types"
)

// QueryVirtualPrometheus godoc
// @Summary 虚拟 Prometheus 即时查询
// @Tags virtual-prometheus
// @Produce json
// @Security BasicAuth
// @Param id path int true "虚拟数据源 ID"
// @Param query query string true "PromQL"
// @Param time query string false "评估时间"
// @Param timeout query string false "超时时间"
// @Success 200 {object} map[string]interface{}
// @Failure 200 {object} httputils.PrometheusErrorResponse
// @Failure 401 {object} httputils.PrometheusErrorResponse
// @Router /api/v1/virtual-datasource/{id}/prometheus/api/v1/query [get]
func (pr *promhubRouter) QueryVirtualPrometheus(c *gin.Context) {
	var (
		uriReq   types.VirtualPrometheusQueryURIRequest
		queryReq types.VirtualPrometheusQueryParamsRequest
		err      error
	)

	if err = httputils.ShouldBindAny(c, nil, &uriReq, &queryReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}

	result, err := pr.c.VirtualDatasource().Query(c, types.VirtualPrometheusQueryRequest{
		ID:      uriReq.ID,
		Query:   queryReq.Query,
		Time:    queryReq.Time,
		Timeout: queryReq.Timeout,
	})
	logging.Debugf("virtual prometheus query datasource_id=%d query=%q time=%q timeout=%q", uriReq.ID, queryReq.Query, queryReq.Time, queryReq.Timeout)
	if err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	httputils.SetPrometheusSuccess(c, result)
}

// QueryVirtualPrometheusPost godoc
// @Summary 虚拟 Prometheus 即时查询 POST
// @Tags virtual-prometheus
// @Accept json
// @Produce json
// @Security BasicAuth
// @Param id path int true "虚拟数据源 ID"
// @Param request body types.VirtualPrometheusQueryBodyRequest true "查询参数"
// @Success 200 {object} map[string]interface{}
// @Failure 200 {object} httputils.PrometheusErrorResponse
// @Failure 401 {object} httputils.PrometheusErrorResponse
// @Router /api/v1/virtual-datasource/{id}/prometheus/api/v1/query [post]
func (pr *promhubRouter) QueryVirtualPrometheusPost(c *gin.Context) {
	var (
		uriReq  types.VirtualPrometheusQueryURIRequest
		bodyReq types.VirtualPrometheusQueryBodyRequest
		err     error
	)

	if err = c.ShouldBindUri(&uriReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	if err = c.ShouldBind(&bodyReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}

	result, err := pr.c.VirtualDatasource().Query(c, types.VirtualPrometheusQueryRequest{
		ID:      uriReq.ID,
		Query:   bodyReq.Query,
		Time:    bodyReq.Time,
		Timeout: bodyReq.Timeout,
	})
	logging.Debugf("virtual prometheus query(post) datasource_id=%d query=%q time=%q timeout=%q", uriReq.ID, bodyReq.Query, bodyReq.Time, bodyReq.Timeout)
	if err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	httputils.SetPrometheusSuccess(c, result)
}

// QueryRangeVirtualPrometheus godoc
// @Summary 虚拟 Prometheus 区间查询
// @Tags virtual-prometheus
// @Produce json
// @Security BasicAuth
// @Param id path int true "虚拟数据源 ID"
// @Param query query string true "PromQL"
// @Param start query string true "开始时间"
// @Param end query string true "结束时间"
// @Param step query string true "步长"
// @Param timeout query string false "超时时间"
// @Success 200 {object} map[string]interface{}
// @Failure 200 {object} httputils.PrometheusErrorResponse
// @Failure 401 {object} httputils.PrometheusErrorResponse
// @Router /api/v1/virtual-datasource/{id}/prometheus/api/v1/query_range [get]
func (pr *promhubRouter) QueryRangeVirtualPrometheus(c *gin.Context) {
	var (
		uriReq   types.VirtualPrometheusQueryURIRequest
		queryReq types.VirtualPrometheusQueryRangeParamsRequest
		err      error
	)
	if err = httputils.ShouldBindAny(c, nil, &uriReq, &queryReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	result, err := pr.c.VirtualDatasource().QueryRange(c, types.VirtualPrometheusQueryRangeRequest{
		ID:      uriReq.ID,
		Query:   queryReq.Query,
		Start:   queryReq.Start,
		End:     queryReq.End,
		Step:    queryReq.Step,
		Timeout: queryReq.Timeout,
	})
	logging.Debugf("virtual prometheus query_range datasource_id=%d query=%q start=%q end=%q step=%q timeout=%q", uriReq.ID, queryReq.Query, queryReq.Start, queryReq.End, queryReq.Step, queryReq.Timeout)
	if err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	httputils.SetPrometheusSuccess(c, result)
}

// QueryRangeVirtualPrometheusPost godoc
// @Summary 虚拟 Prometheus 区间查询 POST
// @Tags virtual-prometheus
// @Accept json
// @Produce json
// @Security BasicAuth
// @Param id path int true "虚拟数据源 ID"
// @Param request body types.VirtualPrometheusQueryRangeBodyRequest true "查询参数"
// @Success 200 {object} map[string]interface{}
// @Failure 200 {object} httputils.PrometheusErrorResponse
// @Failure 401 {object} httputils.PrometheusErrorResponse
// @Router /api/v1/virtual-datasource/{id}/prometheus/api/v1/query_range [post]
func (pr *promhubRouter) QueryRangeVirtualPrometheusPost(c *gin.Context) {
	var (
		uriReq  types.VirtualPrometheusQueryURIRequest
		bodyReq types.VirtualPrometheusQueryRangeBodyRequest
		err     error
	)
	if err = c.ShouldBindUri(&uriReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	if err = c.ShouldBind(&bodyReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	result, err := pr.c.VirtualDatasource().QueryRange(c, types.VirtualPrometheusQueryRangeRequest{
		ID:      uriReq.ID,
		Query:   bodyReq.Query,
		Start:   bodyReq.Start,
		End:     bodyReq.End,
		Step:    bodyReq.Step,
		Timeout: bodyReq.Timeout,
	})
	logging.Debugf("virtual prometheus query_range(post) datasource_id=%d query=%q start=%q end=%q step=%q timeout=%q", uriReq.ID, bodyReq.Query, bodyReq.Start, bodyReq.End, bodyReq.Step, bodyReq.Timeout)
	if err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	httputils.SetPrometheusSuccess(c, result)
}

// LabelsVirtualPrometheus godoc
// @Summary 虚拟 Prometheus 查询标签名
// @Tags virtual-prometheus
// @Produce json
// @Security BasicAuth
// @Param id path int true "虚拟数据源 ID"
// @Param start query string false "开始时间"
// @Param end query string false "结束时间"
// @Success 200 {object} map[string]interface{}
// @Failure 200 {object} httputils.PrometheusErrorResponse
// @Failure 401 {object} httputils.PrometheusErrorResponse
// @Router /api/v1/virtual-datasource/{id}/prometheus/api/v1/labels [get]
func (pr *promhubRouter) LabelsVirtualPrometheus(c *gin.Context) {
	var (
		uriReq   types.VirtualPrometheusQueryURIRequest
		queryReq types.VirtualPrometheusLabelsParamsRequest
		err      error
	)
	if err = httputils.ShouldBindAny(c, nil, &uriReq, &queryReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	result, err := pr.c.VirtualDatasource().Labels(c, types.VirtualPrometheusLabelsRequest{
		ID:    uriReq.ID,
		Start: queryReq.Start,
		End:   queryReq.End,
	})
	logging.Debugf("virtual prometheus labels datasource_id=%d start=%q end=%q", uriReq.ID, queryReq.Start, queryReq.End)
	if err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	httputils.SetPrometheusSuccess(c, result)
}

// LabelsVirtualPrometheusPost godoc
// @Summary 虚拟 Prometheus 查询标签名 POST
// @Tags virtual-prometheus
// @Accept json
// @Produce json
// @Security BasicAuth
// @Param id path int true "虚拟数据源 ID"
// @Param request body types.VirtualPrometheusLabelsBodyRequest true "查询参数"
// @Success 200 {object} map[string]interface{}
// @Failure 200 {object} httputils.PrometheusErrorResponse
// @Failure 401 {object} httputils.PrometheusErrorResponse
// @Router /api/v1/virtual-datasource/{id}/prometheus/api/v1/labels [post]
func (pr *promhubRouter) LabelsVirtualPrometheusPost(c *gin.Context) {
	var (
		uriReq  types.VirtualPrometheusQueryURIRequest
		bodyReq types.VirtualPrometheusLabelsBodyRequest
		err     error
	)
	if err = c.ShouldBindUri(&uriReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	if err = c.ShouldBind(&bodyReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	result, err := pr.c.VirtualDatasource().Labels(c, types.VirtualPrometheusLabelsRequest{
		ID:    uriReq.ID,
		Start: bodyReq.Start,
		End:   bodyReq.End,
	})
	logging.Debugf("virtual prometheus labels(post) datasource_id=%d start=%q end=%q", uriReq.ID, bodyReq.Start, bodyReq.End)
	if err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	httputils.SetPrometheusSuccess(c, result)
}

// LabelValuesVirtualPrometheus godoc
// @Summary 虚拟 Prometheus 查询标签值
// @Tags virtual-prometheus
// @Produce json
// @Security BasicAuth
// @Param id path int true "虚拟数据源 ID"
// @Param label path string true "标签名"
// @Param start query string false "开始时间"
// @Param end query string false "结束时间"
// @Success 200 {object} map[string]interface{}
// @Failure 200 {object} httputils.PrometheusErrorResponse
// @Failure 401 {object} httputils.PrometheusErrorResponse
// @Router /api/v1/virtual-datasource/{id}/prometheus/api/v1/label/{label}/values [get]
func (pr *promhubRouter) LabelValuesVirtualPrometheus(c *gin.Context) {
	var (
		uriReq   types.VirtualPrometheusLabelValuesURIRequest
		queryReq types.VirtualPrometheusLabelsParamsRequest
		err      error
	)
	if err = httputils.ShouldBindAny(c, nil, &uriReq, &queryReq); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	result, err := pr.c.VirtualDatasource().LabelValues(c, types.VirtualPrometheusLabelValuesRequest{
		ID:    uriReq.ID,
		Label: uriReq.Label,
		Start: queryReq.Start,
		End:   queryReq.End,
	})
	logging.Debugf("virtual prometheus label_values datasource_id=%d label=%q start=%q end=%q", uriReq.ID, uriReq.Label, queryReq.Start, queryReq.End)
	if err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	httputils.SetPrometheusSuccess(c, result)
}

// BuildInfoVirtualPrometheus godoc
// @Summary 虚拟 Prometheus 构建信息
// @Tags virtual-prometheus
// @Produce json
// @Security BasicAuth
// @Param id path int true "虚拟数据源 ID"
// @Success 200 {object} map[string]interface{}
// @Failure 200 {object} httputils.PrometheusErrorResponse
// @Failure 401 {object} httputils.PrometheusErrorResponse
// @Router /api/v1/virtual-datasource/{id}/prometheus/api/v1/status/buildinfo [get]
func (pr *promhubRouter) BuildInfoVirtualPrometheus(c *gin.Context) {
	var (
		uriReq types.VirtualPrometheusQueryURIRequest
		err    error
	)
	if err = httputils.ShouldBindAny(c, nil, &uriReq, nil); err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	result, err := pr.c.VirtualDatasource().BuildInfo(c, uriReq.ID)
	if err != nil {
		httputils.SetPrometheusFailed(c, err)
		return
	}
	httputils.SetPrometheusSuccess(c, result)
}
