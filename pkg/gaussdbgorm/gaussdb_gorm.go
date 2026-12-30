package gaussdbgorm

import (
	"context"
	"database/sql"
	"gin_template/pkg/logger"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/things-go/gormzap"
	"gorm.io/driver/gaussdb"
	"gorm.io/gorm"
	glog "gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type GaussDBConf struct {
	Host     string `yaml:"HOST"`
	Port     int    `yaml:"PORT"`
	User     string `yaml:"USER"`
	Password string `yaml:"PASSWORD"`
	DbName   string `yaml:"DATABASE"`
	Sslmode  string `yaml:"SSLMODE"`
}

func gaussDBDNSBuilder(g *GaussDBConf) string {
	dsnBuilder := strings.Builder{}
	dsnBuilder.WriteString("host=")
	dsnBuilder.WriteString(g.Host)
	dsnBuilder.WriteString(" port=")
	dsnBuilder.WriteString(strconv.Itoa(g.Port))
	dsnBuilder.WriteString(" user=")
	dsnBuilder.WriteString(g.User)
	dsnBuilder.WriteString(" password=")
	dsnBuilder.WriteString(g.Password)
	dsnBuilder.WriteString(" dbname=")
	dsnBuilder.WriteString(g.DbName)
	dsnBuilder.WriteString(" sslmode=")
	dsnBuilder.WriteString(g.Sslmode)
	dsnBuilder.WriteString(" TimeZone=")
	dsnBuilder.WriteString("Asia/Shanghai")
	return dsnBuilder.String()
}

type GaussDBTool struct {
	GDB      *gorm.DB
	onceConn sync.Once
	cfg      GaussDBConf
}

func NewGaussDBTool(cfg GaussDBConf) *GaussDBTool {
	return &GaussDBTool{cfg: cfg}
}

func (gt *GaussDBTool) Connect() error {
	var err error
	gt.onceConn.Do(func() {
		l := gormzap.New(logger.GetLogger(), gormzap.WithConfig(glog.Config{
			SlowThreshold: time.Second, // 一秒以上才算慢SQL
			LogLevel:      glog.Warn,   // 日志等级
		}))
		gt.GDB, err = gorm.Open(
			gaussdb.New(gaussdb.Config{DSN: gaussDBDNSBuilder(&gt.cfg)}),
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
		db, err = gt.GDB.DB()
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
		logger.Info("GaussDB connect...")
	})
	return err
}

func (gt *GaussDBTool) Close() error {
	logger.Info("GaussDB closed")
	if gt.GDB != nil {
		db, err := gt.GDB.DB()
		if err != nil {
			return err
		}
		err = db.Close()
		return err
	}
	return nil
}
