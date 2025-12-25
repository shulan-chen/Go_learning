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
	zkAddr := "192.168.31.200:2181"
	serviceName := "UserInfoService"
	//hostPort := "127.0.0.1:8080"

	registerService(zkAddr, serviceName, nodeName, serviceAddr)

}
