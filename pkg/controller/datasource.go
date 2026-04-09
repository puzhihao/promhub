package controller

import (
	"context"
	"errors"

	"github.com/jinzhu/copier"
	"github.com/puzhihao/promhub/cmd/app/config"
	"github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/types"
)

type DataSourceGetter interface {
	DataSource() DataSourceInterface
}

type DataSourceInterface interface {
	Create(ctx context.Context, req types.CreateDatasourceRequest) error
	Get(ctx context.Context, req types.GetDatasourceRequest) (*model.Datasource, error)
	List(ctx context.Context, req types.ListDatasourceRequest) (*types.ListDatasourceResponse, error)
	Delete(ctx context.Context, req types.DeleteDatasourceRequest) error
}

type DataSourceController struct {
	factory db.ShareDaoFactory
	cfg     config.Config
}

func NewDataSource(f db.ShareDaoFactory, cfg config.Config) *DataSourceController {
	return &DataSourceController{
		factory: f,
		cfg:     cfg,
	}
}

func (d *DataSourceController) Create(ctx context.Context, req types.CreateDatasourceRequest) error {
	logging.Infof("create datasource request name=%q type=%q enabled=%t", req.Name, req.Type, boolValue(req.Enabled, true))
	ds := &model.Datasource{
		Name:        req.Name,
		Type:        req.Type,
		Category:    model.DatasourceCategoryMetric,
		Description: req.Description,
		Enabled:     boolValue(req.Enabled, true),
	}

	var object interface{}

	switch req.Type {
	case model.DatasourceTypePrometheus:
		if req.Prometheus == nil {
			return errors.New("prometheus is required")
		}

		prom := &model.PrometheusDatasource{}
		if err := copier.Copy(prom, req.Prometheus); err != nil {
			return err
		}
		object = prom

	default:
		return errors.New("invalid data type")
	}

	return d.factory.DataSource().Create(ctx, ds, object)
}

func (d *DataSourceController) Get(ctx context.Context, req types.GetDatasourceRequest) (*model.Datasource, error) {
	if req.ID == 0 {
		return nil, errors.New("id is required")
	}

	logging.Debugf("get datasource request id=%d", req.ID)
	return d.factory.DataSource().Get(ctx, req.ID)
}

func (d *DataSourceController) List(ctx context.Context, req types.ListDatasourceRequest) (*types.ListDatasourceResponse, error) {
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

	items, total, err := d.factory.DataSource().List(ctx, types.ListDatasourceRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}
	logging.Debugf("list datasource request page=%d page_size=%d total=%d", page, pageSize, total)

	return &types.ListDatasourceResponse{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (d *DataSourceController) Delete(ctx context.Context, req types.DeleteDatasourceRequest) error {
	if req.ID == 0 {
		return errors.New("id is required")
	}

	logging.Infof("delete datasource request id=%d", req.ID)
	return d.factory.DataSource().Delete(ctx, req.ID)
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
