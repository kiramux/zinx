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

// Test PreHandle
func (p *PingRouter) PreHandle(request ziface.IRequest) {
	fmt.Println("Call Router PreHandle...")
	_, err := request.GetConnection().GetTCPConnection().Write([]byte("before ping...\n"))
	if err != nil {
		fmt.Println("call back before ping err")
	}
}

// Test Handle
func (p *PingRouter) Handle(request ziface.IRequest) {
	fmt.Println("Call Router Handle...")
	_, err := request.GetConnection().GetTCPConnection().Write([]byte("ping...ping...ping...\n"))
	if err != nil {
		fmt.Println("call back ping...ping...ping... err")
	}
}

// Test PostHandle
func (p *PingRouter) PostHandle(request ziface.IRequest) {
	fmt.Println("Call Router PostHandle...")
	_, err := request.GetConnection().GetTCPConnection().Write([]byte("after ping...\n"))
	if err != nil {
		fmt.Println("call back after ping err")
	}
}

func main() {
	// 1. 创建一个 server 句柄，使用 Zinx 的 API
	s := znet.NewServer("[ZinxV0.3]")
	// 2. AddRouter
	s.AddRouter(&PingRouter{})
	// 3. 启动 server
	s.Serve()
}
