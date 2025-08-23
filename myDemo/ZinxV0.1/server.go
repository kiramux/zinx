package main

import (
	"zinx/znet"
)

/*
	基于 Zinx 框架开发的服务器端应用程序
*/

func main() {
	// 1. 创建一个 server 句柄，使用 Zinx 的 API
	s := znet.NewServer("[ZinxV0.1]")
	// 2. 启动 server
	s.Serve()
}
