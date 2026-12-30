package syscfg

import (
	"fmt"
	"testing"
)

func TestInit(t *testing.T) {
	Init(SIT, "", 0, "", "", "", "")
	fmt.Printf("%+v\n", Cfg)
	Init("", "", 0, "", "", "", "")
	fmt.Printf("%+v\n", Cfg)
}
