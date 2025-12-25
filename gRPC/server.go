package gRPC

// 1.需要监听
// 2.需要实例化gRPC服务端
// 3.在gRPC商注册微服务
// 4.启动服务端
import (
	"context"
	"fmt"
	"net"

	grpc "google.golang.org/grpc"
)

type UserInfoService struct {
	UnimplementedUserInfoServiceServer
}

var u = UserInfoService{}

func (s *UserInfoService) GetUserInfo(ctx context.Context, req *UserRequest) (resp *UserResponse, err error) {
	fmt.Println("接收到客户端请求")
	name := req.Name
	// 根据用户名查询用户信息
	if name == "zs" {
		resp = &UserResponse{
			Id:    1,
			Name:  "zs",
			Age:   20,
			Hobby: []string{"篮球", "足球"},
		}
		return resp, nil
	}
	return nil, fmt.Errorf("用户不存在")
}

func StartServer() {

	// 启动服务
	// 地址
	addr := "127.0.0.1:8080"
	// 1.监听
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Printf("监听异常:%s\n", err)
	}
	fmt.Printf("监听端口：%s\n", addr)
	// 2.实例化gRPC
	s := grpc.NewServer()
	// 3.在gRPC上注册微服务
	RegisterUserInfoServiceServer(s, &u)
	// 4.启动服务端
	s.Serve(listener)

}
