package obmysqlgorm

import (
	"context"
	"fmt"
	"gin_template/pkg/logger"
	"os"
	"testing"

	"gorm.io/gorm"
)

func TestMain(m *testing.M) {
	logger.InitLogger(false)
	code := m.Run()
	os.Exit(code)
}

func TestConnect(t *testing.T) {
	obm := NewOceanBaseMysqlTool(OceanBaseMysqlConf{
		Host:     "127.0.0.1",
		Port:     2881,
		User:     "root@test",
		Password: "OceanBase@1",
		DbName:   "test",
	})
	err := obm.Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		err := obm.Close()
		if err != nil {
			t.Fatal(err)
		}
	}()

	res, err := gorm.G[int](obm.GDB).Raw("select 1").Find(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(res)
}
