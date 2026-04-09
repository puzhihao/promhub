package server

import (
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/puzhihao/promhub/cmd/app/config"
	"github.com/puzhihao/promhub/pkg/alerting"
	"github.com/puzhihao/promhub/pkg/controller"
	promhubdb "github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/logging"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const (
	defaultConfigFile = "./config/config.yaml"
	defaultDataDir    = "/data"
	defaultListen     = 8090
	defaultRetainDays = 5

	maxIdleConns = 10
	maxOpenConns = 100
)

type Options struct {
	ComponentConfig *config.Config
	ConfigFile      string

	Factory promhubdb.ShareDaoFactory

	db           *gorm.DB
	HttpEngine   *gin.Engine
	Controller   controller.PromhubInterface
	AlertManager *alerting.Manager
}

func NewOptions() (*Options, error) {
	var configFile string

	if cfgFile := os.Getenv("ConfigFile"); cfgFile != "" {
		configFile = cfgFile
	} else {
		configFile = defaultConfigFile
	}
	return &Options{
		HttpEngine: gin.New(),
		ConfigFile: configFile,
	}, nil
}

func (o *Options) Complete() error {
	o.ComponentConfig = config.LoadConfig(o.ConfigFile)
	logging.Configure(o.ComponentConfig.Logging.Level)
	logging.Infof("loading config config_file=%s", o.ConfigFile)
	if err := o.registerDB(); err != nil {
		logging.Errorf("register db failed err=%v", err)
		return err
	}
	o.Controller = controller.New(*o.ComponentConfig, o.Factory)
	o.AlertManager = alerting.NewManager(o.Factory)
	logging.Infof("server options completed listen_addr=%s:%d", o.ComponentConfig.App.Host, o.ComponentConfig.App.Port)
	return nil
}

func (o *Options) registerDB() error {
	sqlConfig := o.ComponentConfig.Mysql
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8&parseTime=True&loc=Local",
		sqlConfig.User,
		sqlConfig.Password,
		sqlConfig.Host,
		sqlConfig.Port,
		sqlConfig.Name)

	opt := &gorm.Config{
		Logger: promhubdb.NewGormLogger(200 * time.Millisecond),
	}
	db, err := gorm.Open(mysql.Open(dsn), opt)
	if err != nil {
		logging.Errorf("open mysql failed host=%s port=%d db=%s err=%v", sqlConfig.Host, sqlConfig.Port, sqlConfig.Name, err)
		return err
	}
	o.db = db

	sqlDB, err := db.DB()
	if err != nil {
		logging.Errorf("get sql db handle failed err=%v", err)
		return err
	}
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	o.Factory, err = promhubdb.NewDaoFactory(db, true)
	if err == nil {
		logging.Infof("mysql connected host=%s port=%d db=%s max_idle_conns=%d max_open_conns=%d", sqlConfig.Host, sqlConfig.Port, sqlConfig.Name, maxIdleConns, maxOpenConns)
	}
	return err
}
