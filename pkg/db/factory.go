package db

import "gorm.io/gorm"

type ShareDaoFactory interface {
	DataSource() DataSourceInterface
	VirtualDatasource() VirtualDatasourceInterface
	AlertRule() AlertRuleInterface
	AlertReceiver() AlertReceiverInterface
}

type shareDaoFactory struct {
	db *gorm.DB
}

func (f *shareDaoFactory) DataSource() DataSourceInterface { return newDataSource(f.db) }
func (f *shareDaoFactory) VirtualDatasource() VirtualDatasourceInterface {
	return newVirtualDatasource(f.db)
}
func (f *shareDaoFactory) AlertRule() AlertRuleInterface { return newAlertRule(f.db) }
func (f *shareDaoFactory) AlertReceiver() AlertReceiverInterface {
	return newAlertReceiver(f.db)
}

func NewDaoFactory(db *gorm.DB, migrate bool) (ShareDaoFactory, error) {
	if migrate {
		// 自动创建指定模型的数据库表结构
		if err := newMigrator(db).AutoMigrate(); err != nil {
			return nil, err
		}
	}

	return &shareDaoFactory{
		db: db,
	}, nil
}
