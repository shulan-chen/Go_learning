// server.go
package hello

import (
	"context"
	"log"

	"github.com/apache/thrift/lib/go/thrift"
)

type HelloServiceHandler struct {
}

func (h *HelloServiceHandler) SayHello(ctx context.Context, req *HelloRequest) (*HelloResponse, error) {
	log.Printf("收到请求: %s", req.Name)
	return &HelloResponse{
		Message: "Hello, " + req.Name + "!",
	}, nil
}

func StartThriftServer() {
	transportFactory := thrift.NewTFramedTransportFactory(thrift.NewTTransportFactory())
	protocolFactory := thrift.NewTBinaryProtocolFactoryDefault()

	handler := &HelloServiceHandler{}
	processor := NewHelloServiceProcessor(handler)

	serverTransport, err := thrift.NewTServerSocket("127.0.0.1:9090")
	if err != nil {
		log.Fatal(err)
	}

	server := thrift.NewTSimpleServer4(
		processor,
		serverTransport,
		transportFactory,
		protocolFactory,
	)

	log.Println("HelloService 启动，监听端口 9090...")
	if err := server.Serve(); err != nil {
		log.Fatal(err)
	}
}
