package configs

import (
	"gin_template/pkg/syscfg"
	"testing"
)

func TestDBConfig(t *testing.T) {
	err := InitAllDBConfig(syscfg.DEV)
	if err != nil {
		t.Error(err)
		return
	}
}
