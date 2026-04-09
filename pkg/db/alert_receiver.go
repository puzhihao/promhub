package db

import (
	"context"

	"github.com/puzhihao/promhub/pkg/db/model"
	"gorm.io/gorm"
)

type AlertReceiverInterface interface {
	Create(ctx context.Context, receiver *model.AlertReceiver) error
	Get(ctx context.Context, id uint64) (*model.AlertReceiver, error)
	List(ctx context.Context, page, pageSize int) ([]*model.AlertReceiver, int64, error)
	Delete(ctx context.Context, id uint64) error
	Bind(ctx context.Context, virtualDatasourceID, receiverID uint64) error
	Unbind(ctx context.Context, virtualDatasourceID, receiverID uint64) error
	ListByVirtualDatasource(ctx context.Context, virtualDatasourceID uint64) ([]*model.AlertReceiver, error)
}

func newAlertReceiver(db *gorm.DB) AlertReceiverInterface {
	return &alertReceiver{db: db}
}

type alertReceiver struct {
	db *gorm.DB
}

func (a *alertReceiver) Create(ctx context.Context, receiver *model.AlertReceiver) error {
	return a.db.WithContext(ctx).Create(receiver).Error
}

func (a *alertReceiver) Get(ctx context.Context, id uint64) (*model.AlertReceiver, error) {
	var receiver model.AlertReceiver
	if err := a.db.WithContext(ctx).First(&receiver, id).Error; err != nil {
		return nil, err
	}
	return &receiver, nil
}

func (a *alertReceiver) List(ctx context.Context, page, pageSize int) ([]*model.AlertReceiver, int64, error) {
	var items []*model.AlertReceiver
	var total int64
	query := a.db.WithContext(ctx).Model(&model.AlertReceiver{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (a *alertReceiver) Delete(ctx context.Context, id uint64) error {
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("alert_receiver_id = ?", id).Delete(&model.VirtualDatasourceAlertReceiver{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.AlertReceiver{}, id).Error
	})
}

func (a *alertReceiver) Bind(ctx context.Context, virtualDatasourceID, receiverID uint64) error {
	binding := &model.VirtualDatasourceAlertReceiver{
		VirtualDatasourceID: virtualDatasourceID,
		AlertReceiverID:     receiverID,
	}
	return a.db.WithContext(ctx).Where(model.VirtualDatasourceAlertReceiver{
		VirtualDatasourceID: virtualDatasourceID,
		AlertReceiverID:     receiverID,
	}).FirstOrCreate(binding).Error
}

func (a *alertReceiver) Unbind(ctx context.Context, virtualDatasourceID, receiverID uint64) error {
	return a.db.WithContext(ctx).
		Where("virtual_datasource_id = ? AND alert_receiver_id = ?", virtualDatasourceID, receiverID).
		Delete(&model.VirtualDatasourceAlertReceiver{}).Error
}

func (a *alertReceiver) ListByVirtualDatasource(ctx context.Context, virtualDatasourceID uint64) ([]*model.AlertReceiver, error) {
	var items []*model.AlertReceiver
	err := a.db.WithContext(ctx).
		Model(&model.AlertReceiver{}).
		Joins("JOIN virtual_datasource_alert_receivers ON virtual_datasource_alert_receivers.alert_receiver_id = alert_receivers.id").
		Where("virtual_datasource_alert_receivers.virtual_datasource_id = ? AND alert_receivers.enabled = ?", virtualDatasourceID, true).
		Order("alert_receivers.id asc").
		Find(&items).Error
	return items, err
}
