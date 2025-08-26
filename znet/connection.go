package znet

import (
	"fmt"
	"net"
	"zinx/utils"
	"zinx/ziface"
)

/*
	连接模块
*/

type Connection struct {
	// 当前连接的 socket TCP 套接字
	Conn *net.TCPConn

	// 连接的ID
	ConnID uint32

	// 当前的连接状态
	isClosed bool

	// 告知当前连接已经退出/停止的 channel
	ExitChan chan bool

	// 该连接处理方法Router
	Router ziface.IRouter
}

// 连接的读业务方法
func (c *Connection) StartReader() {
	fmt.Println("Reader goroutine is running...")
	defer fmt.Println("connId = ", c.ConnID, "Reader is exited, remote addr is", c.RemoteAddr().String())
	defer c.Stop()

	for {
		// 读取客户端的数据到 buf 中，最大 512 字节
		buf := make([]byte, utils.GlobalObject.MaxPackageSize)
		cnt, err := c.Conn.Read(buf)
		if err != nil {
			fmt.Println("recv buf err", err)
			continue
		}

		// 得到 buf 数据，把 buf 和 Conn 封装成 Request
		req := Request{
			conn: c,
			data: buf[:cnt],
		}

		// 执行注册的路由方法
		go func(request ziface.IRequest) {
			c.Router.PreHandle(request)
			c.Router.Handle(request)
			c.Router.PostHandle(request)
		}(&req)

	}
}

func (c *Connection) Start() {
	fmt.Println("Conn Start() ... ConnID = ", c.ConnID)
	// 启动从当前连接的读数据的业务
	go c.StartReader()
	// TODO 从当前连接写数据的业务
}

// 停止连接 结束当前连接的工作
func (c *Connection) Stop() {
	println("Conn Stop().. ConnID = ", c.ConnID)

	// 如果当前连接已经关闭
	if c.isClosed {
		return
	}

	c.isClosed = true

	// 关闭 socket 连接
	c.Conn.Close()
	// 回收资源，关闭 channel
	close(c.ExitChan)
}

// 获取当前连接的绑定 socket conn
func (c *Connection) GetTCPConnection() *net.TCPConn {
	return c.Conn
}

// 获取当前连接模块的连接ID
func (c *Connection) GetConnID() uint32 {
	return c.ConnID
}

// 获取远程客户端的 TCP 状态 IP port
func (c *Connection) RemoteAddr() net.Addr {
	return c.Conn.RemoteAddr()
}

// 发送数据，将数据发送给远程客户端
func (c *Connection) Send([]byte) error {
	return nil
}

// 初始化连接模块的方法
func NewConnection(conn *net.TCPConn, connID uint32, router ziface.IRouter) *Connection {
	c := &Connection{
		Conn:     conn,
		ConnID:   connID,
		Router:   router,
		isClosed: false,
		ExitChan: make(chan bool, 1),
	}
	return c
}
