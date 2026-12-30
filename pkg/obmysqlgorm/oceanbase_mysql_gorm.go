package obmysqlgorm

import (
	"context"
	"database/sql"
	"gin_template/pkg/logger"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/things-go/gormzap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	glog "gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type OceanBaseMysqlConf struct {
	Host     string `yaml:"HOST"`
	Port     int    `yaml:"PORT"`
	User     string `yaml:"USER"`
	Password string `yaml:"PASSWORD"`
	DbName   string `yaml:"DATABASE"`
}

func oceanBaseDNSBuilder(o *OceanBaseMysqlConf) string {
	// dsn := "user_name:******@tcp(host:port)/schema_name?charset=utf8mb4&parseTime=True&loc=Local"
	dsnBuilder := strings.Builder{}
	dsnBuilder.WriteString(o.User)
	dsnBuilder.WriteString(":")
	dsnBuilder.WriteString(o.Password)
	dsnBuilder.WriteString("@tcp(")
	dsnBuilder.WriteString(o.Host)
	dsnBuilder.WriteString(":")
	dsnBuilder.WriteString(strconv.Itoa(o.Port))
	dsnBuilder.WriteString(")/")
	dsnBuilder.WriteString(o.DbName)
	dsnBuilder.WriteString("?charset=utf8mb4&parseTime=True&loc=Local")
	return dsnBuilder.String()
}

type OceanBaseMysqlTool struct {
	GDB      *gorm.DB
	onceConn sync.Once
	cfg      OceanBaseMysqlConf
}

func NewOceanBaseMysqlTool(cfg OceanBaseMysqlConf) *OceanBaseMysqlTool {
	return &OceanBaseMysqlTool{cfg: cfg}
}

func (obm *OceanBaseMysqlTool) Connect() error {
	var err error
	obm.onceConn.Do(func() {
		l := gormzap.New(logger.GetLogger(), gormzap.WithConfig(glog.Config{
			SlowThreshold: time.Second, // 一秒以上才算慢SQL
			LogLevel:      glog.Warn,   // 日志等级
		}))
		obm.GDB, err = gorm.Open(
			mysql.Open(oceanBaseDNSBuilder(&obm.cfg)),
			&gorm.Config{
				NamingStrategy: schema.NamingStrategy{
					SingularTable: true, // 禁用复数表名
					TablePrefix:   "",
				},
				QueryFields: true, // 避免部分struct内gorm column大小写导致绑定失败
				Logger:      l,
			})
		if err != nil {
			return
		}
		var db *sql.DB
		db, err = obm.GDB.DB()
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.TODO(), time.Second*5)
		defer cancel()
		err = db.PingContext(ctx)
		if err != nil {
			return
		}
		// SetMaxIdleCons 设置连接池中的最大闲置连接数。
		db.SetMaxIdleConns(3)
		// SetMaxOpenCons 设置数据库的最大连接数量。
		db.SetMaxOpenConns(3)
		// SetConnMaxLifetiment 设置连接的最大可复用时间。
		db.SetConnMaxLifetime(time.Hour)
		logger.Info("OceanBase(mysql) connect...")
	})
	return err
}

func (obm *OceanBaseMysqlTool) Close() error {
	logger.Info("OceanBase(mysql) closed")
	if obm.GDB != nil {
		db, err := obm.GDB.DB()
		if err != nil {
			return err
		}
		err = db.Close()
		return err
	}
	return nil
}
