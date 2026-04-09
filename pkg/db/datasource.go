package db

import (
	"context"
	"fmt"

	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/types"
	"gorm.io/gorm"
)

type DataSourceInterface interface {
	Create(ctx context.Context, datasource *model.Datasource, object interface{}) error
	Get(ctx context.Context, id uint64) (*model.Datasource, error)
	List(ctx context.Context, req types.ListDatasourceRequest) ([]*model.Datasource, int64, error)
	Delete(ctx context.Context, id uint64) error
}

func newDataSource(db *gorm.DB) DataSourceInterface {
	return &datasource{db}
}

type datasource struct {
	db *gorm.DB
}

func (ds *datasource) Create(ctx context.Context, datasource *model.Datasource, object interface{}) error {
	return ds.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 创建主表
		if err := tx.Create(datasource).Error; err != nil {
			return err
		}

		// 2. 根据具体类型设置外键
		switch v := object.(type) {
		case *model.PrometheusDatasource:
			v.DatasourceID = datasource.ID
			if err := tx.Create(v).Error; err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported datasource object type: %T", object)
		}

		logging.Infof("datasource created id=%d name=%q type=%q", datasource.ID, datasource.Name, datasource.Type)
		return nil
	})
}

func (ds *datasource) List(ctx context.Context, req types.ListDatasourceRequest) ([]*model.Datasource, int64, error) {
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

	var datasources []*model.Datasource
	var total int64

	query := ds.db.WithContext(ctx).Model(&model.Datasource{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Preload("PrometheusDatasource").
		Order("id desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&datasources).Error
	if err != nil {
		return nil, 0, err
	}
	logging.Debugf("datasource listed page=%d page_size=%d total=%d count=%d", page, pageSize, total, len(datasources))
	return datasources, total, nil
}

func (ds *datasource) Get(ctx context.Context, id uint64) (*model.Datasource, error) {
	var datasource model.Datasource
	err := ds.db.WithContext(ctx).
		Preload("PrometheusDatasource").
		First(&datasource, id).Error
	if err != nil {
		return nil, err
	}
	logging.Debugf("datasource loaded id=%d name=%q type=%q", datasource.ID, datasource.Name, datasource.Type)
	return &datasource, nil
}

func (ds *datasource) Delete(ctx context.Context, id uint64) error {
	return ds.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var datasource model.Datasource
		if err := tx.First(&datasource, id).Error; err != nil {
			return err
		}

		var referenceCount int64
		if err := tx.Model(&model.VirtualDatasourceMember{}).Where("datasource_id = ?", datasource.ID).Count(&referenceCount).Error; err != nil {
			return err
		}
		if referenceCount > 0 {
			return fmt.Errorf("datasource %d is referenced by virtual datasource members", datasource.ID)
		}

		switch datasource.Type {
		case model.DatasourceTypePrometheus:
			if err := tx.Where("datasource_id = ?", datasource.ID).Delete(&model.PrometheusDatasource{}).Error; err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported datasource type: %s", datasource.Type)
		}

		if err := tx.Unscoped().Delete(&datasource).Error; err != nil {
			return err
		}

		logging.Infof("datasource deleted id=%d name=%q type=%q", datasource.ID, datasource.Name, datasource.Type)
		return nil
	})
}
