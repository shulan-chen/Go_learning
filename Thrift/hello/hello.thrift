// hello.thrift
namespace go hello

struct HelloRequest {
    1: string name
}

struct HelloResponse {
    1: string message
}

service HelloService {
    HelloResponse SayHello(1: HelloRequest req)
}