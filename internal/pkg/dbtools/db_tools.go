package dbtools

import (
	"gin_template/internal/pkg/configs"
	"gin_template/pkg/gaussdbgorm"
	"gin_template/pkg/mongodb"
)

var MT *mongodb.MongoDBTool

func InitMongoDBTool() error {
	MT = mongodb.NewMongoDBTool(*configs.MgConf)
	return MT.Connect()
}
func CloseMongoDBTool() error {
	if MT == nil {
		return nil
	}
	return MT.Close()
}

var GT *gaussdbgorm.GaussDBTool

func InitGaussDBTool() error {
	GT = gaussdbgorm.NewGaussDBTool(*configs.GaussCfg)
	return GT.Connect()
}

func CloseGaussDBTool() error {
	if GT == nil {
		return nil
	}
	return GT.Close()
}
