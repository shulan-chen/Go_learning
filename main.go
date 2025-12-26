package main

import (
	"go_learing/Thrift/hello"
	ginlearning "go_learing/ginLearning"
	"go_learing/injiAndPc"
	"go_learing/kafka"
	loglearning "go_learing/log-learning"
	"go_learing/redis"
	"go_learing/zkhelper"
	"go_learing/zookeeper"
	"time"
)

func testThrift() {
	go hello.StartThriftServer()
	time.Sleep(time.Second)
	hello.StartThriftClient()
}

// func testgRPC() {
// 	go gRPC.StartServer()
// 	time.Sleep(time.Second)
// 	gRPC.StartClient()
// }

func testZookeeper() {
	//go zookeeper.StartConsumer()

	//ctx := context.Background()

	go zookeeper.StartProvider("192.168.31.100:2000", "127.0.0.1:8080")
	time.Sleep(time.Second * 3)

	go zookeeper.StartProvider("192.168.31.200:2000", "127.0.0.1:9090")
	time.Sleep(time.Second * 3)

	select {}
}

/* func testEtcd() {
	go etcd.StartServer("node1")
	time.Sleep(time.Second * 3)
	go etcd.StartServer("node2")
	etcd.StartClient()

} */

func testKafka() {
	go kafka.StartProducer()
	time.Sleep(time.Second * 3)
	kafka.StartConsumer()
}
func testRedis() {
	redis.Start()
}
func testSeelog() {
	loglearning.StartMiotlog()

	loglearning.Start()
}

func testInji() {
	injiAndPc.Action()
}
func testGin() {
	ginlearning.Start()
}
func testZkhelper() {
	zkhelper.Start()
}

func main() {
	go zookeeper.StartProvider("192.168.31.100:2000", "127.0.0.1:8080")
	time.Sleep(time.Second * 3)

	zookeeper.StartCenteredConfig()

}
