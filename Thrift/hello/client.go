// client.go
package hello

import (
	"context"
	"log"
	"time"

	"github.com/apache/thrift/lib/go/thrift"
)

func StartThriftClient() {
	transportFactory := thrift.NewTFramedTransportFactory(thrift.NewTTransportFactory())
	protocolFactory := thrift.NewTBinaryProtocolFactoryDefault()

	socket, err := thrift.NewTSocket("127.0.0.1:9090")
	if err != nil {
		log.Fatal(err)
	}

	transport, err := transportFactory.GetTransport(socket)
	if err != nil {
		log.Fatal(err)
	}

	protocol := protocolFactory.GetProtocol(transport)
	client := NewHelloServiceClientProtocol(transport, protocol, protocol)

	if err := transport.Open(); err != nil {
		log.Fatal(err)
	}
	defer transport.Close()

	req := &HelloRequest{
		Name: "Alice",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("客户端收到响应: %s", resp.Message)
}
