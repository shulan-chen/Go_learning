package httpservermijia

import (
	"fmt"

	"git.n.xiaomi.com/miotopen/httpserver"
	"git.n.xiaomi.com/miotopen/httpserver/wrap"
	"github.com/gin-gonic/gin"
	"github.com/teou/inji"
)

// 处理器请求参数
type HelloReq struct {
	Name string `json:"name"`
}

// 处理器返回值
type HelloRes struct {
	Msg string
}

// 自定义处理器需要满足以下条件
func HelloHandle(c *gin.Context, req *HelloReq) (int, string, error, interface{}, bool) {
	fmt.Printf("req: %#v\n", req)
	return 500, "success", nil, &HelloRes{Msg: "Hello"}, false
}

type MyServer struct{}

// 实现 HttpServerIniter 接口
func (s *MyServer) InitGin(g *gin.Engine) error {
	// 在这个接口中对自定义处理器进行封装, 然后注册到gin中
	handler, err := wrap.Wrap(HelloHandle)
	if err != nil {
		return err
	}
	g.POST("/hello", handler)
	return nil
}

func main() {
	inji.InitDefault()

	// 注入HttpServerIniter
	inji.Reg("httpServerIniter", &MyServer{})

	// 服务启动地址 ddr = ip:port
	inji.Reg("httpServerRunHost", ":8888")

	// 是否优雅停机, 必须要注入, >- 则表示开启优雅停机
	inji.Reg("httpServerGracefulStop", 0)

	// 注册服务port
	inji.Reg("httpServer", (*httpserver.HttpServer)(nil))

	// 阻塞主进程, 保持服务运行状态
	stop := make(chan struct{})
	<-stop

	// 销毁所有的资源,主要是为了触发优雅停机的回调
	inji.Close()
}
