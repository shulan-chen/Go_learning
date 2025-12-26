package zookeeper

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/samuel/go-zookeeper/zk"
)

type ServiceInfo struct {
	HostAndProt     string `json:"address"`
	Weight          int    `json:"weight"`
	Level           int    `json:"server.service.level"`
	Version         int    `json:"version"`
	Implementation  string `json:"implementation"`
	RelayPortRange  string `json:"relay.port.range"`
	ServerGroup     int    `json:"server.group"`
	ExternalIP      string `json:"server.external.ip"`
	TcpPort         int    `json:"tcp.port"`
	ZookeeperConfig string `json:"thrift.runner.zookeeper.config"`
}

// 新增函数：发布 INI 配置到 ZK
func publishConfig(zkAddr, serviceName string) {
	conn, _, err := zk.Connect([]string{zkAddr}, time.Second*5)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	// 1. 确保服务根路径存在
	servicePath := fmt.Sprintf("/services/%s", serviceName)
	exists, _, _ := conn.Exists(servicePath)
	if !exists {
		conn.Create(servicePath, []byte{}, 0, zk.WorldACL(zk.PermAll))
	}

	// 2. 定义配置节点路径 (模拟一个 ini 文件)
	configNodePath := fmt.Sprintf("%s/user_service.ini", servicePath)

	// 3. 定义 INI 格式的内容
	configContent := `
[server]
port = 9090
app_name = user_service_demo

[log]
level = debug
`
	// 4. 创建或更新配置节点 (持久节点)
	exists, stat, _ := conn.Exists(configNodePath)
	if !exists {
		_, err = conn.Create(configNodePath, []byte(configContent), zk.FlagEphemeral, zk.WorldACL(zk.PermAll))
		if err != nil {
			fmt.Printf("创建配置失败: %v\n", err)
		} else {
			fmt.Println("配置 user_service.ini 已发布")
		}
	} else {
		_, err = conn.Set(configNodePath, []byte(configContent), stat.Version)
		if err != nil {
			fmt.Printf("更新配置失败: %v\n", err)
		} else {
			fmt.Println("配置 user_service.ini 已更新")
		}
	}
	select {}
}

func registerService(zkAddr, serviceName, nodeName, hostPort string) {
	conn, _, err := zk.Connect([]string{zkAddr}, time.Second*5)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	// 创建服务节点路径
	servicePath := fmt.Sprintf("/services/%s", serviceName)

	// 创建服务名节点（持久节点）
	exists, _, _ := conn.Exists(servicePath)
	if !exists {
		conn.Create(servicePath, []byte{}, 0, zk.WorldACL(zk.PermAll))
	}
	// 构造服务信息结构体
	serviceInfo := ServiceInfo{
		HostAndProt:    hostPort,
		Weight:         1,
		Level:          10,
		Version:        1,
		RelayPortRange: "33000-33010",
		ServerGroup:    2,
		ExternalIP:     "110.43.39.190",
		TcpPort:        443,
	}

	// 将结构体编码为 JSON
	jsonData, _ := json.Marshal(serviceInfo)

	// 创建临时节点（服务实例）
	nodePath := fmt.Sprintf("%s/%s", servicePath, nodeName)
	_, err = conn.Create(
		nodePath,
		jsonData,
		zk.FlagEphemeral,
		zk.WorldACL(zk.PermAll),
	)

	if err != nil {
		panic(err)
	}

	fmt.Printf("服务已注册到 ZooKeeper: %s\n", hostPort)
	// 模拟服务运行
	fmt.Println("服务运行中...")
	time.Sleep(time.Second * 20)
	select {}
}

func StartProvider(nodeName, serviceAddr string) {
	zkAddr := "10.201.144.200:2181"
	serviceName := "UserInfoService"
	//hostPort := "127.0.0.1:8080"

	// 修改点：先发布配置，这样 centeredConfig 启动时能读到
	publishConfig(zkAddr, serviceName)

	registerService(zkAddr, serviceName, nodeName, serviceAddr)

}
