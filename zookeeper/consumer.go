// consumer.go
package zookeeper

import (
	"fmt"
	"time"

	"github.com/samuel/go-zookeeper/zk"
)

func watchServiceNodes(conn *zk.Conn, servicePath string) {
	for {
		// 重新注册 Watcher
		children, _, ch, err := conn.ChildrenW(servicePath)
		if err != nil {
			fmt.Println("获取子节点失败:", err)
			time.Sleep(time.Second * 5)
			continue
		}

		// 打印当前服务节点
		fmt.Printf("当前所有可用服务节点: %v\n", children)
		for _, child := range children {
			data, _, _ := conn.Get(servicePath + "/" + child)
			fmt.Printf("服务节点及地址: %s -> %s\n", child, data)
		}

		// 等待 Watcher 事件
		e := <-ch
		if e.Type == zk.EventNotWatching {
			fmt.Println("连接断开，尝试重新连接...")
			continue
		}
		fmt.Printf("服务节点发生变化: %v\n", e)
	}
}

func discoverServices(zkAddr, serviceName string) {
	conn, _, err := zk.Connect([]string{zkAddr}, time.Second*5)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	servicePath := fmt.Sprintf("/services/%s", serviceName)

	// 确保路径存在
	exists, _, err := conn.Exists(servicePath)
	if err != nil {
		panic(err)
	}
	if !exists {
		panic("服务路径不存在: " + servicePath)
	}

	go watchServiceNodes(conn, servicePath)

	// 模拟运行
	fmt.Println("消费者运行中...")
	select {}
}

func StartConsumer() {
	zkAddr := "192.168.31.200:2181"
	serviceName := "UserInfoService"

	discoverServices(zkAddr, serviceName)
}
