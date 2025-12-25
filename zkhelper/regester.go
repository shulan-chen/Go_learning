package zkhelper

import (
	"fmt"
	"reflect"

	"git.n.xiaomi.com/miotopen/configurator"
	"git.n.xiaomi.com/miotopen/zkhelperv2"
	"github.com/teou/implmap"
	"github.com/teou/inji"
)

func init() {
	implmap.Add("configurator", reflect.TypeOf((*configurator.Provider)(nil)))
}

func Start() {

	inji.InitDefault()
	defer inji.Close()

	// inji.Reg("configuratorServiceName", "_test_name")

	cfg := &zkhelperv2.ZkConf{
		Hosts:          []string{"127.0.0.1:2181"},
		Root:           "/services",
		SubPath:        "UserInfoService",
		SessionTimeout: 30,
	}
	inji.RegisterOrFail("zkhelperZkConfig", cfg)

	inji.Reg("zkhelperMyIdc", "_test")
	inji.Reg("idc", "_test")
	inji.RegisterOrFail("zkhelperAutoRun", true)
	inji.Reg("zkhelperMyServicePort", "8080")
	inji.Reg("zkhelperDoRegister", true)

	h := inji.RegisterOrFail("zkhelper", (*zkhelperv2.ZkHelper)(nil)).(*zkhelperv2.ZkHelper)

	if h == nil {
		fmt.Println("init zkhelper fail")
		return
	}

	select {}

}
