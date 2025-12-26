package zookeeper

import (
	"fmt"

	"git.n.xiaomi.com/miotopen/centcfg"
	"git.n.xiaomi.com/miotopen/zkhelperv2"
	"github.com/teou/inji"
)

func StartCenteredConfig() {

	inji.InitDefault()
	defer inji.Close()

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
	inji.Reg("zkhelperMyServicePort", 8080)
	inji.Reg("zkhelperDoRegister", true)
	inji.Reg("configuratorServiceName", "user_service")

	zkhelper := inji.RegisterOrFail("zkhelper", (*zkhelperv2.ZkHelper)(nil)).(*zkhelperv2.ZkHelper)

	if zkhelper == nil {
		fmt.Println("init zkhelper fail")
		return
	}

	//inji.Reg("fileProviderConfigFilePath","/tmp")
	inji.Reg("centeredConfigPath", "/services/UserInfoService")
	inji.Reg("centeredConfigBackupDir", "/tmp")
	inji.Reg("centeredConfigReloadInterval", 60)
	inji.RegisterOrFailSingle("zkHelper", zkhelper)

	// 修改点：将 (*centcfg.ICenteredConfig)(nil) 改为 (*centcfg.CenteredConfig)(nil)
	// inji 需要具体的 struct 类型来执行 new() 操作和依赖注入。
	// 创建完成后，因为它实现了 ICenteredConfig 接口，所以可以安全地断言为接口类型。
	configurator := inji.RegisterOrFail("centeredConfig", (*centcfg.CenteredConfig)(nil)).(centcfg.ICenteredConfig)

	// CFG 的参数是 ZK 下的子节点名称（文件名），例如 "user_service.ini"
	// 这里的 "user_service.ini" 需要由 provider 写入到 ZK 中
	cfgFile := configurator.CFG("user_service.ini")

	if cfgFile != nil {
		// 使用 ini 库的方法读取具体的配置项
		// 假设 ini 内容为:
		// [server]
		// port = 9090
		port := cfgFile.Section("server").Key("port").String()
		fmt.Printf("Config Loaded: server.port = %s\n", port)
	} else {
		fmt.Println("Config file 'user_service.ini' not found or not loaded yet.")
	}

	select {}
}
