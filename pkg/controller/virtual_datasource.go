package controller

import (
	"context"
	"errors"
	"strings"

	"github.com/puzhihao/promhub/cmd/app/config"
	"github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/prom"
	"github.com/puzhihao/promhub/pkg/types"
	"golang.org/x/crypto/bcrypt"
)

type VirtualDatasourceGetter interface {
	VirtualDatasource() VirtualDatasourceInterface
}

type VirtualDatasourceInterface interface {
	Create(ctx context.Context, req types.CreateVirtualDatasourceRequest) error
	Get(ctx context.Context, req types.GetVirtualDatasourceRequest) (*model.VirtualDatasource, error)
	List(ctx context.Context, req types.ListVirtualDatasourceRequest) (*types.ListVirtualDatasourceResponse, error)
	Delete(ctx context.Context, req types.DeleteVirtualDatasourceRequest) error
	Query(ctx context.Context, req types.VirtualPrometheusQueryRequest) (map[string]interface{}, error)
	QueryRange(ctx context.Context, req types.VirtualPrometheusQueryRangeRequest) (map[string]interface{}, error)
	Labels(ctx context.Context, req types.VirtualPrometheusLabelsRequest) (map[string]interface{}, error)
	LabelValues(ctx context.Context, req types.VirtualPrometheusLabelValuesRequest) (map[string]interface{}, error)
	BuildInfo(ctx context.Context, id uint64) (map[string]interface{}, error)
}

type VirtualDatasourceController struct {
	factory db.ShareDaoFactory
	cfg     config.Config
	prom    *prom.VirtualService
}

func NewVirtualDatasource(f db.ShareDaoFactory, cfg config.Config) *VirtualDatasourceController {
	return &VirtualDatasourceController{
		factory: f,
		cfg:     cfg,
		prom:    prom.NewVirtualService(f),
	}
}

func (v *VirtualDatasourceController) Create(ctx context.Context, req types.CreateVirtualDatasourceRequest) error {
	logging.Infof("create virtual datasource request name=%q type=%q enabled=%t route_mode=%q members=%d auth_enabled=%t",
		req.Name, req.Type, boolValue(req.Enabled, true), req.RouteMode, len(req.Members), req.Auth != nil && boolValue(req.Auth.Enabled, false))
	if err := normalizeVirtualDatasourceAuth(req.Auth); err != nil {
		return err
	}
	if req.Auth != nil && boolValue(req.Auth.Enabled, false) {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Auth.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		req.Auth.Password = string(hashedPassword)
	}
	return v.factory.VirtualDatasource().CreateByRequest(ctx, req)
}

func (v *VirtualDatasourceController) Get(ctx context.Context, req types.GetVirtualDatasourceRequest) (*model.VirtualDatasource, error) {
	if req.ID == 0 {
		return nil, errors.New("id is required")
	}

	logging.Debugf("get virtual datasource request id=%d", req.ID)
	return v.factory.VirtualDatasource().Get(ctx, req.ID)
}

func (v *VirtualDatasourceController) List(ctx context.Context, req types.ListVirtualDatasourceRequest) (*types.ListVirtualDatasourceResponse, error) {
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

	items, total, err := v.factory.VirtualDatasource().List(ctx, types.ListVirtualDatasourceRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}
	logging.Debugf("list virtual datasource request page=%d page_size=%d total=%d", page, pageSize, total)

	return &types.ListVirtualDatasourceResponse{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (v *VirtualDatasourceController) Delete(ctx context.Context, req types.DeleteVirtualDatasourceRequest) error {
	if req.ID == 0 {
		return errors.New("id is required")
	}

	logging.Infof("delete virtual datasource request id=%d", req.ID)
	return v.factory.VirtualDatasource().Delete(ctx, req.ID)
}

func (v *VirtualDatasourceController) Query(ctx context.Context, req types.VirtualPrometheusQueryRequest) (map[string]interface{}, error) {
	return v.prom.Query(ctx, req)
}

func (v *VirtualDatasourceController) QueryRange(ctx context.Context, req types.VirtualPrometheusQueryRangeRequest) (map[string]interface{}, error) {
	return v.prom.QueryRange(ctx, req)
}

func (v *VirtualDatasourceController) Labels(ctx context.Context, req types.VirtualPrometheusLabelsRequest) (map[string]interface{}, error) {
	return v.prom.Labels(ctx, req)
}

func (v *VirtualDatasourceController) LabelValues(ctx context.Context, req types.VirtualPrometheusLabelValuesRequest) (map[string]interface{}, error) {
	return v.prom.LabelValues(ctx, req)
}

func (v *VirtualDatasourceController) BuildInfo(ctx context.Context, id uint64) (map[string]interface{}, error) {
	return v.prom.BuildInfo(ctx, id)
}

func normalizeVirtualDatasourceAuth(auth *types.VirtualDatasourceAuthRequest) error {
	if auth == nil {
		return nil
	}

	if !boolValue(auth.Enabled, false) {
		auth.Type = model.VirtualDatasourceAuthTypeNone
		auth.Username = ""
		auth.Password = ""
		return nil
	}

	auth.Type = strings.TrimSpace(auth.Type)
	auth.Username = strings.TrimSpace(auth.Username)
	if auth.Type == "" {
		auth.Type = model.VirtualDatasourceAuthTypeBasic
	}
	if auth.Type != model.VirtualDatasourceAuthTypeBasic {
		return errors.New("virtual datasource auth type is invalid")
	}
	if auth.Username == "" {
		return errors.New("virtual datasource auth username is required")
	}
	if auth.Password == "" {
		return errors.New("virtual datasource auth password is required")
	}

	return nil
}
