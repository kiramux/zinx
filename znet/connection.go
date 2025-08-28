package znet

import (
	"errors"
	"fmt"
	"io"
	"net"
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
		// buf := make([]byte, utils.GlobalObject.MaxPackageSize)
		// cnt, err := c.Conn.Read(buf)
		// if err != nil {
		// 	fmt.Println("recv buf err", err)
		// 	continue
		// }

		// 创建一个拆包解包的对象
		dp := NewDataPack()

		// 读取客户端的 Msg Head 二进制流 8个字节
		headData := make([]byte, dp.GetHeadLen())
		if _, err := io.ReadFull(c.GetTCPConnection(), headData); err != nil {
			fmt.Println("read msg head error: ", err)
			break
		}

		// 拆包，得到 MsgID 和 msgDataLen 放在 msg 消息中
		msg, err := dp.Unpack(headData)
		if err != nil {
			fmt.Println("unpack headData error: ", err)
			break
		}

		// 根据 dataLen 再次读取 Data， 放在 msg,Data 中
		var data []byte
		if msg.GetMsgLen() > 0 {
			// 创建一个缓存区
			data = make([]byte, msg.GetMsgLen())

			// 把 data 读入缓存区
			if _, err := io.ReadFull(c.GetTCPConnection(), data); err != nil {
				fmt.Println("read msg data err: ", err)
				break
			}
			msg.SetData(data)
		}

		// 得到 buf 数据，把 buf 和 Conn 封装成 Request
		req := Request{
			conn: c,
			msg:  msg,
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

// 提供一个 SendMsg 方法，将我们要发送给客户端的数据，先封包，再发送
func (c *Connection) SendMsg(msgId uint32, data []byte) error {
	if c.isClosed {
		return errors.New("Connection closed when send msg")
	}

	// 将 data 封包 MsgDataLen|MsgID|Data
	dp := NewDataPack()

	binaryData, err := dp.Pack(NewMsgPackage(msgId, data))
	if err != nil {
		fmt.Println("Pack error msg id = ", msgId)
		return errors.New("Pack msg error")
	}

	// 将数据发送给客户端
	if _, err := c.Conn.Write(binaryData); err != nil {
		fmt.Println("Write msg id ", msgId, " error : ", err)
		return errors.New("conn Write error")
	}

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
