package controller

import (
	"github.com/puzhihao/promhub/cmd/app/config"
	"github.com/puzhihao/promhub/pkg/db"
)

type PromhubInterface interface {
	DataSourceGetter
	VirtualDatasourceGetter
	AlertRuleGetter
	AlertReceiverGetter
}

type rain struct {
	factory db.ShareDaoFactory
	cfg     config.Config
}

func (p *rain) DataSource() DataSourceInterface { return NewDataSource(p.factory, p.cfg) }
func (p *rain) VirtualDatasource() VirtualDatasourceInterface {
	return NewVirtualDatasource(p.factory, p.cfg)
}
func (p *rain) AlertRule() AlertRuleInterface { return NewAlertRule(p.factory) }
func (p *rain) AlertReceiver() AlertReceiverInterface {
	return NewAlertReceiver(p.factory)
}

func New(cfg config.Config, f db.ShareDaoFactory) PromhubInterface {
	return &rain{
		factory: f,
		cfg:     cfg,
	}
}
