package ziface

import "net"

// 定义连接模块的抽象层
type IConnection interface {
	// 启动连接 让当前的连接准备开始工作
	Start()
	// 停止连接 结束当前连接的工作
	Stop()
	// 获取当前连接的绑定 socket conn
	GetTCPConnection() *net.TCPConn
	// 获取当前连接模块的连接ID
	GetConnID() uint32
	// 获取远程客户端的 TCP 状态 IP port
	RemoteAddr() net.Addr
	// 提供一个 SendMsg 方法，将我们要发送给客户端的数据，先封包，再发送
	SendMsg(msgId uint32, data []byte) error
	// 设置连接属性
	SetProperty(key string, value string)
	// 获取连接属性
	GetProperty(key string) (interface{}, error)
	// 移除连接属性
	RemoveProperty(key string)
}

// 定义一个处理连接业务的方法
type HandleFunc func(*net.TCPConn, []byte, int) error
