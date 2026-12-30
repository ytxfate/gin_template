package configs

import (
	"gin_template/pkg/gaussdbgorm"
	"gin_template/pkg/mongodb"
	"gin_template/pkg/nacos"
	"gin_template/pkg/syscfg"

	"gopkg.in/yaml.v3"
)

var MgConf *mongodb.MongodbConf

func initMgConf(env syscfg.DeployEnv, nacosToken string) {
	dataId := "mongodb-standalone-test-test"
	if env == syscfg.PROD {
		dataId = "mongodb-rs-database-user"
	}
	cfg, _, err := nacos.NacosCli.GetConfig(nacosToken, dataId)
	if err != nil {
		panic(err)
	}
	err = yaml.Unmarshal([]byte(cfg), &MgConf)
	if err != nil {
		panic(err)
	}
}

var GaussCfg *gaussdbgorm.GaussDBConf

func initGaussCfg(env syscfg.DeployEnv, nacosToken string) {
	dataId := "gaussdb-standalone-test-test"
	if env == syscfg.PROD {
		dataId = "gaussdb-rs-database-user"
	}
	cfg, _, err := nacos.NacosCli.GetConfig(nacosToken, dataId)
	if err != nil {
		panic(err)
	}
	err = yaml.Unmarshal([]byte(cfg), &GaussCfg)
	if err != nil {
		panic(err)
	}
}

func InitAllDBConfig(env syscfg.DeployEnv) error {
	token, err := nacos.NacosCli.Login()
	if err != nil {
		return err
	}
	initMgConf(env, token)
	initGaussCfg(env, token)
	return nil
}
