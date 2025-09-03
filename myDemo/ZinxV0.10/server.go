package main

import (
	"fmt"
	"zinx/ziface"
	"zinx/znet"
)

/*
	基于 Zinx 框架开发的服务器端应用程序
*/

// 自定义 PingRouter 路由
type PingRouter struct {
	znet.BaseRouter
}

func (r *PingRouter) Handle(request ziface.IRequest) {
	fmt.Println("Call PingRouter Handle...")
	// 先读取客户端的数据，再回写 ping...ping...ping
	fmt.Println("recv from client: msgID = ", request.GetMsgID(),
		" , data = ", string(request.GetData()))
	if err := request.GetConnection().SendMsg(200, []byte("ping...ping...ping")); err != nil {
		fmt.Println(err)
	}

}

// hello Zinx test 自定义路由
type HelloZinxRouter struct {
	znet.BaseRouter
}

func (r *HelloZinxRouter) Handle(request ziface.IRequest) {
	fmt.Println("Call HelloRouter Handle...")
	// 先读取客户端的数据，再回写
	fmt.Println("recv from client: msgID = ", request.GetMsgID(),
		" , data = ", string(request.GetData()))
	if err := request.GetConnection().SendMsg(201, []byte("Hello Welcome to Zinx!")); err != nil {
		fmt.Println(err)
	}

}

// 创建连接之后执行的钩子函数

func DoConntionBegin(conn ziface.IConnection) {
	fmt.Println("=====> DoConnectionBegin is Called...")
	if err := conn.SendMsg(202, []byte("DoConnection BEGIN")); err != nil {
		fmt.Println(err)
	}

	// 给当前的连接设置一些属性
	fmt.Println("Ser conn property ...")
	conn.SetProperty("Name", "Myname")
	conn.SetProperty("E-mail", "myname@gmail.com")
}

// 连接断开之前执行的钩子函数
func DoConntionLost(conn ziface.IConnection) {
	fmt.Println("=====> DoConnectionLost is Called...")
	fmt.Println("conn ID = ", conn.GetConnID(), " is lost...")

	// 获取连接属性
	if name, err := conn.GetProperty("Name"); err == nil {
		fmt.Println("Name = ", name)
	}
	if email, err := conn.GetProperty("E-mail"); err == nil {
		fmt.Println("E-mail = ", email)
	}
}

func main() {
	// 1. 创建一个 server 句柄，使用 Zinx 的 API
	s := znet.NewServer("[ZinxV0.9]")

	// 2. 注册连接 Hook 钩子函数
	s.SetOnConnStart(DoConntionBegin)
	s.SetOnConnStop(DoConntionLost)

	// 3. AddRouter
	s.AddRouter(0, &PingRouter{})
	s.AddRouter(1, &HelloZinxRouter{})
	// 4. 启动 server
	s.Serve()
}
