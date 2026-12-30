package nacos

import (
	"fmt"
	"gin_template/pkg/logger"
	"gin_template/pkg/syscfg"
	"testing"
)

func TestNacosLogin(t *testing.T) {
	syscfg.Init("", "", 0, "", "", "", "")
	logger.InitLogger(false)
	token, err := NacosCli.Login()
	fmt.Println(token, err)
	cfg, ty, err := NacosCli.GetConfig(token, "mongodb-standalone-test-test")
	fmt.Println(cfg, ty, err)
}
