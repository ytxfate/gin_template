package mongodb

import (
	"context"
	"gin_template/pkg/logger"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type MongodbConf struct {
	Url       string `yaml:"URL"`        // 有此项则优先用此项进行数据库连接否则用 HOST 和 PORT 连接
	Username  string `yaml:"USERNAME"`   // 用户名
	Password  string `yaml:"PASSWORD"`   // 密码
	DefaultDB string `yaml:"DEFAULT_DB"` // 默认数据库
}

type MongoDBTool struct {
	Cli      *mongo.Client
	DB       *mongo.Database
	onceConn sync.Once
	cfg      MongodbConf
}

func NewMongoDBTool(cfg MongodbConf) *MongoDBTool {
	return &MongoDBTool{cfg: cfg}
}

func (mg *MongoDBTool) Connect() error {
	var err error
	mg.onceConn.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		opts := options.ClientOptions{}
		opts.SetAuth(options.Credential{
			AuthSource: mg.cfg.DefaultDB,
			Username:   mg.cfg.Username,
			Password:   mg.cfg.Password,
		})
		opts.SetHosts(strings.Split(mg.cfg.Url, ","))
		opts.SetMaxPoolSize(3) // 设置最大连接池
		mg.Cli, err = mongo.Connect(&opts)
		if err != nil {
			return
		}
		err = mg.Cli.Ping(ctx, readpref.Primary())
		if err != nil {
			return
		}
		logger.Infof("MongoDB connect...")
		mg.DB = mg.Cli.Database(mg.cfg.DefaultDB)
	})
	return err
}

func (mg *MongoDBTool) Close() error {
	logger.Info("MongoDB closed")
	if mg.Cli != nil {
		ctx, cannel := context.WithTimeout(context.TODO(), time.Second*5)
		defer cannel()
		err := mg.Cli.Disconnect(ctx)
		return err
	}
	return nil
}
