package main

import (
	"fmt"
	"zinx/ziface"
	"zinx/znet"
)

/*
	基于 Zinx 框架开发的服务器端应用程序
*/

type PingRouter struct {
	znet.BaseRouter
}

// Test Handle
func (p *PingRouter) Handle(request ziface.IRequest) {
	fmt.Println("Call Router Handle...")
	// 先读取客户端的数据，再回写 ping...ping...ping
	fmt.Println("recv from client: msgID = ", request.GetMsgID(),
		" , data = ", string(request.GetData()))
	if err := request.GetConnection().SendMsg(1, []byte("ping...ping...ping")); err != nil {
		fmt.Println(err)
	}

}

func main() {
	// 1. 创建一个 server 句柄，使用 Zinx 的 API
	s := znet.NewServer("[ZinxV0.5]")
	// 2. AddRouter
	s.AddRouter(&PingRouter{})
	// 3. 启动 server
	s.Serve()
}
