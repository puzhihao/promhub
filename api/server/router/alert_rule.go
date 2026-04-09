package router

import (
	"github.com/gin-gonic/gin"
	"github.com/puzhihao/promhub/api/httputils"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/types"
)

// CreateAlertRule godoc
// @Summary 创建告警规则
// @Tags alert-rule
// @Accept json
// @Produce json
// @Param id path int true "虚拟数据源 ID"
// @Param request body types.CreateAlertRuleRequest true "创建告警规则请求"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id}/alert-rules [post]
func (pr *promhubRouter) CreateAlertRule(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		uriReq types.VirtualPrometheusQueryURIRequest
		req    types.CreateAlertRuleRequest
		err    error
	)
	if err = httputils.ShouldBindAny(c, &req, &uriReq, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err = pr.c.AlertRule().Create(c, uriReq.ID, req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}

// GetAlertRule godoc
// @Summary 获取告警规则详情
// @Tags alert-rule
// @Produce json
// @Param id path int true "虚拟数据源 ID，传 0 表示全部"
// @Param rule_id path int true "告警规则 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id}/alert-rules/{rule_id} [get]
func (pr *promhubRouter) GetAlertRule(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.AlertRuleURIRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, &req, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	resp.Result, err = pr.c.AlertRule().Get(c, req.RuleID)
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}

// ListAlertRules godoc
// @Summary 分页查询告警规则
// @Tags alert-rule
// @Produce json
// @Param id path int true "虚拟数据源 ID"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id}/alert-rules [get]
func (pr *promhubRouter) ListAlertRules(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		uriReq types.ListAlertRuleURIRequest
		req    struct {
			Page     int `form:"page" json:"page"`
			PageSize int `form:"page_size" json:"page_size"`
		}
		err error
	)
	if err = c.ShouldBindUri(&uriReq); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err = c.ShouldBindQuery(&req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	resp.Result, err = pr.c.AlertRule().List(c, types.ListAlertRuleRequest{
		VirtualDatasourceID: uriReq.VirtualDatasourceID,
		Page:                req.Page,
		PageSize:            req.PageSize,
	})
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}

// DeleteAlertRule godoc
// @Summary 删除告警规则
// @Tags alert-rule
// @Produce json
// @Param id path int true "虚拟数据源 ID"
// @Param rule_id path int true "告警规则 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id}/alert-rules/{rule_id} [delete]
func (pr *promhubRouter) DeleteAlertRule(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.AlertRuleURIRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, &req, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err = pr.c.AlertRule().Delete(c, req.RuleID); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}

// EvaluateAlertRule godoc
// @Summary 手动评估告警规则
// @Tags alert-rule
// @Produce json
// @Param id path int true "虚拟数据源 ID"
// @Param rule_id path int true "告警规则 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id}/alert-rules/{rule_id}/evaluate [post]
func (pr *promhubRouter) EvaluateAlertRule(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.AlertRuleURIRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, &req, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	logging.Infof("manual evaluate alert rule request virtual_datasource_id=%d rule_id=%d", req.VirtualDatasourceID, req.RuleID)
	if err = pr.c.AlertRule().Evaluate(c, req.RuleID); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	logging.Infof("manual evaluate alert rule completed virtual_datasource_id=%d rule_id=%d", req.VirtualDatasourceID, req.RuleID)
	httputils.SetSuccess(c, resp)
}

// ListAlerts godoc
// @Summary 分页查询告警实例
// @Tags alert
// @Produce json
// @Param virtual_datasource_id query int false "虚拟数据源 ID"
// @Param state query string false "告警状态"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} httputils.Response
// @Router /api/v1/alerts [get]
func (pr *promhubRouter) ListAlerts(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.ListAlertsRequest
		err error
	)
	if err = c.ShouldBindQuery(&req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	resp.Result, err = pr.c.AlertRule().ListAlerts(c, req)
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}
