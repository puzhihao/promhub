package router

import (
	"github.com/gin-gonic/gin"
	"github.com/puzhihao/promhub/api/httputils"
	"github.com/puzhihao/promhub/pkg/types"
)

// CreateAlertReceiver godoc
// @Summary 创建通知接收器
// @Tags alert-receiver
// @Accept json
// @Produce json
// @Param request body types.CreateAlertReceiverRequest true "创建通知接收器请求"
// @Success 200 {object} httputils.Response
// @Router /api/v1/alert-receiver [post]
func (pr *promhubRouter) CreateAlertReceiver(c *gin.Context) {
	resp := httputils.NewResponse()
	var req types.CreateAlertReceiverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err := pr.c.AlertReceiver().Create(c, req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}

// GetAlertReceiver godoc
// @Summary 获取通知接收器详情
// @Tags alert-receiver
// @Produce json
// @Param receiver_id path int true "通知接收器 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/alert-receiver/{receiver_id} [get]
func (pr *promhubRouter) GetAlertReceiver(c *gin.Context) {
	resp := httputils.NewResponse()
	var req types.GetAlertReceiverRequest
	if err := c.ShouldBindUri(&req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	result, err := pr.c.AlertReceiver().Get(c, req.ID)
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	resp.Result = result
	httputils.SetSuccess(c, resp)
}

// ListAlertReceivers godoc
// @Summary 分页查询通知接收器
// @Tags alert-receiver
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} httputils.Response
// @Router /api/v1/alert-receiver [get]
func (pr *promhubRouter) ListAlertReceivers(c *gin.Context) {
	resp := httputils.NewResponse()
	var req types.ListAlertReceiverRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	result, err := pr.c.AlertReceiver().List(c, req)
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	resp.Result = result
	httputils.SetSuccess(c, resp)
}

// DeleteAlertReceiver godoc
// @Summary 删除通知接收器
// @Tags alert-receiver
// @Produce json
// @Param receiver_id path int true "通知接收器 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/alert-receiver/{receiver_id} [delete]
func (pr *promhubRouter) DeleteAlertReceiver(c *gin.Context) {
	resp := httputils.NewResponse()
	var req types.DeleteAlertReceiverRequest
	if err := c.ShouldBindUri(&req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err := pr.c.AlertReceiver().Delete(c, req.ID); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}

// BindAlertReceiver godoc
// @Summary 绑定通知接收器到虚拟数据源
// @Tags alert-receiver
// @Accept json
// @Produce json
// @Param id path int true "虚拟数据源 ID"
// @Param request body types.BindAlertReceiverRequest true "绑定请求"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id}/alert-receivers [post]
func (pr *promhubRouter) BindAlertReceiver(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		uriReq types.VirtualPrometheusQueryURIRequest
		req    types.BindAlertReceiverRequest
	)
	if err := c.ShouldBindUri(&uriReq); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err := pr.c.AlertReceiver().Bind(c, uriReq.ID, req.AlertReceiverID); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}

// UnbindAlertReceiver godoc
// @Summary 解绑通知接收器
// @Tags alert-receiver
// @Produce json
// @Param id path int true "虚拟数据源 ID"
// @Param receiver_id path int true "通知接收器 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id}/alert-receivers/{receiver_id} [delete]
func (pr *promhubRouter) UnbindAlertReceiver(c *gin.Context) {
	resp := httputils.NewResponse()
	var req types.VirtualDatasourceReceiverURIRequest
	if err := c.ShouldBindUri(&req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err := pr.c.AlertReceiver().Unbind(c, req.VirtualDatasourceID, req.ReceiverID); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	httputils.SetSuccess(c, resp)
}
