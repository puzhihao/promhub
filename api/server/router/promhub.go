package router

import (
	"github.com/gin-gonic/gin"
	"github.com/puzhihao/promhub/api/httputils"
	"github.com/puzhihao/promhub/cmd/app/server"
	"github.com/puzhihao/promhub/pkg/controller"
	"github.com/puzhihao/promhub/pkg/types"
)

type promhubRouter struct {
	c controller.PromhubInterface
}

func NewRouter(o *server.Options) {
	s := &promhubRouter{
		c: o.Controller,
	}
	s.initRoutes(o.HttpEngine)
}

func (pr *promhubRouter) initRoutes(httpEngine *gin.Engine) {
	datasSourceRoute := httpEngine.Group("/api/v1/datasource")
	{
		datasSourceRoute.DELETE("/:id", pr.DeleteDataSource)
		datasSourceRoute.GET("/:id", pr.GetDataSource)
		datasSourceRoute.GET("", pr.ListDataSource)
		datasSourceRoute.POST("", pr.CreateDataSource)
	}

	alertReceiverRoute := httpEngine.Group("/api/v1/alert-receiver")
	{
		alertReceiverRoute.GET("", pr.ListAlertReceivers)
		alertReceiverRoute.POST("", pr.CreateAlertReceiver)
		alertReceiverRoute.GET("/:receiver_id", pr.GetAlertReceiver)
		alertReceiverRoute.DELETE("/:receiver_id", pr.DeleteAlertReceiver)
	}

	virtualDatasourceRoute := httpEngine.Group("/api/v1/virtual-datasource")
	{
		virtualDatasourceRoute.DELETE("/:id", pr.DeleteVirtualDataSource)
		virtualDatasourceRoute.GET("/:id", pr.GetVirtualDataSource)
		virtualDatasourceRoute.GET("", pr.ListVirtualDataSource)
		virtualDatasourceRoute.POST("", pr.CreateVirtualDataSource)
		virtualDatasourceRoute.GET("/:id/alert-rules", pr.ListAlertRules)
		virtualDatasourceRoute.POST("/:id/alert-rules", pr.CreateAlertRule)
		virtualDatasourceRoute.GET("/:id/alert-rules/:rule_id", pr.GetAlertRule)
		virtualDatasourceRoute.DELETE("/:id/alert-rules/:rule_id", pr.DeleteAlertRule)
		virtualDatasourceRoute.POST("/:id/alert-rules/:rule_id/evaluate", pr.EvaluateAlertRule)
		virtualDatasourceRoute.POST("/:id/alert-receivers", pr.BindAlertReceiver)
		virtualDatasourceRoute.DELETE("/:id/alert-receivers/:receiver_id", pr.UnbindAlertReceiver)
		prometheusRoute := virtualDatasourceRoute.Group("/:id/prometheus/api/v1", pr.VirtualDatasourceAuthMiddleware())
		{
			prometheusRoute.GET("/status/buildinfo", pr.BuildInfoVirtualPrometheus)
			prometheusRoute.GET("/query", pr.QueryVirtualPrometheus)
			prometheusRoute.POST("/query", pr.QueryVirtualPrometheusPost)
			prometheusRoute.GET("/query_range", pr.QueryRangeVirtualPrometheus)
			prometheusRoute.POST("/query_range", pr.QueryRangeVirtualPrometheusPost)
			prometheusRoute.GET("/labels", pr.LabelsVirtualPrometheus)
			prometheusRoute.POST("/labels", pr.LabelsVirtualPrometheusPost)
			prometheusRoute.GET("/label/:label/values", pr.LabelValuesVirtualPrometheus)
		}
	}

	httpEngine.GET("/api/v1/alerts", pr.ListAlerts)
}

// DeleteDataSource godoc
// @Summary 删除真实数据源
// @Tags datasource
// @Produce json
// @Param id path int true "数据源 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/datasource/{id} [delete]
func (pr *promhubRouter) DeleteDataSource(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.DeleteDatasourceRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, &req, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	if err = pr.c.DataSource().Delete(c, req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	httputils.SetSuccess(c, resp)
}

// GetDataSource godoc
// @Summary 获取真实数据源详情
// @Tags datasource
// @Produce json
// @Param id path int true "数据源 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/datasource/{id} [get]
func (pr *promhubRouter) GetDataSource(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.GetDatasourceRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, &req, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	resp.Result, err = pr.c.DataSource().Get(c, req)
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	httputils.SetSuccess(c, resp)
}

// ListDataSource godoc
// @Summary 分页查询真实数据源
// @Tags datasource
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} httputils.Response
// @Router /api/v1/datasource [get]
func (pr *promhubRouter) ListDataSource(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.ListDatasourceRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, nil, &req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	resp.Result, err = pr.c.DataSource().List(c, req)
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	httputils.SetSuccess(c, resp)
}

// CreateDataSource godoc
// @Summary 创建真实数据源
// @Tags datasource
// @Accept json
// @Produce json
// @Param request body types.CreateDatasourceRequest true "创建真实数据源请求"
// @Success 200 {object} httputils.Response
// @Router /api/v1/datasource [post]
func (pr *promhubRouter) CreateDataSource(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.CreateDatasourceRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, &req, nil, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err = pr.c.DataSource().Create(c, req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	httputils.SetSuccess(c, resp)
}

// CreateVirtualDataSource godoc
// @Summary 创建虚拟数据源
// @Tags virtual-datasource
// @Accept json
// @Produce json
// @Param request body types.CreateVirtualDatasourceRequest true "创建虚拟数据源请求"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource [post]
func (pr *promhubRouter) CreateVirtualDataSource(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.CreateVirtualDatasourceRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, &req, nil, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}
	if err = pr.c.VirtualDatasource().Create(c, req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	httputils.SetSuccess(c, resp)
}

// DeleteVirtualDataSource godoc
// @Summary 删除虚拟数据源
// @Tags virtual-datasource
// @Produce json
// @Param id path int true "虚拟数据源 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id} [delete]
func (pr *promhubRouter) DeleteVirtualDataSource(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.DeleteVirtualDatasourceRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, &req, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	if err = pr.c.VirtualDatasource().Delete(c, req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	httputils.SetSuccess(c, resp)
}

// GetVirtualDataSource godoc
// @Summary 获取虚拟数据源详情
// @Tags virtual-datasource
// @Produce json
// @Param id path int true "虚拟数据源 ID"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource/{id} [get]
func (pr *promhubRouter) GetVirtualDataSource(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.GetVirtualDatasourceRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, &req, nil); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	resp.Result, err = pr.c.VirtualDatasource().Get(c, req)
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	httputils.SetSuccess(c, resp)
}

// ListVirtualDataSource godoc
// @Summary 分页查询虚拟数据源
// @Tags virtual-datasource
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} httputils.Response
// @Router /api/v1/virtual-datasource [get]
func (pr *promhubRouter) ListVirtualDataSource(c *gin.Context) {
	resp := httputils.NewResponse()
	var (
		req types.ListVirtualDatasourceRequest
		err error
	)
	if err = httputils.ShouldBindAny(c, nil, nil, &req); err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	resp.Result, err = pr.c.VirtualDatasource().List(c, req)
	if err != nil {
		httputils.SetFailed(c, resp, err)
		return
	}

	httputils.SetSuccess(c, resp)
}
