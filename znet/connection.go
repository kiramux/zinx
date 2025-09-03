package znet

import (
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"zinx/utils"
	"zinx/ziface"
)

/*
	连接模块
*/

type Connection struct {
	// 当前 Conn 隶属于哪个 server
	TCPServer ziface.IServer

	// 当前连接的 socket TCP 套接字
	Conn *net.TCPConn

	// 连接的ID
	ConnID uint32

	// 当前的连接状态
	isClosed bool

	// 告知当前连接已经退出/停止的 channel，由 Reader 告知 Writer 退出
	ExitChan chan bool

	// 无缓冲的管道，用于读写 Goroutine 之间的消息痛心
	msgChan chan []byte
	// 消息的管理 MsgID 和对应的处理业务 API 关系
	MsgHandler ziface.MsgHandle

	// 连接属性的集合
	property map[string]interface{}
	// 保护连接属性的读写锁
	propertyLock sync.RWMutex
}

// 连接的读业务方法
func (c *Connection) StartReader() {
	fmt.Println("[Reader goroutine is running]")
	defer fmt.Println("[Reader is exited], connId = ", c.ConnID, " , remote addr is", c.RemoteAddr().String())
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

		if utils.GlobalObject.WorkerPoolSize > 0 {
			// 已经开启了工作池机制，将消息发送给 Worker 工作池处理即可
			c.MsgHandler.SendMsgToTaskQueue(&req)
		} else {
			// 从路由中，找到注册绑定的 Conn 对应的 router 调用
			// 根据绑定好的 MsgID 找到对应处理 API 业务 执行
			go c.MsgHandler.DoMsgHandler(&req)
		}

	}
}

/*
	写消息的 goroutine ，专门给发送客户端消息的模块
*/

func (c *Connection) StartWriter() {
	fmt.Println("[Writer goroutine is running]")
	defer fmt.Println("[conn Writer exit!]", c.RemoteAddr().String())

	// 不断地阻塞 等待 channel 的消息，写给客户端
	for {
		select {
		case data := <-c.msgChan:
			// 有数据要写给客户端
			if _, err := c.Conn.Write(data); err != nil {
				fmt.Println("Send data error,", err)
				return
			}
		case <-c.ExitChan:
			// 代表 Reader 已经退出，此时 Writer 也要退出
			return
		}
	}
}

func (c *Connection) Start() {
	fmt.Println("Conn Start() ... ConnID = ", c.ConnID)
	// 启动从当前连接的读数据的业务
	go c.StartReader()
	// 启动从当前连接写数据的业务
	go c.StartWriter()

	// 按照开发者注册的 创建连接之后需要调用的处理业务，执行对应 Hook 函数
	c.TCPServer.CallOnConnStart(c)
}

// 停止连接 结束当前连接的工作
func (c *Connection) Stop() {
	println("Conn Stop().. ConnID = ", c.ConnID)

	// 如果当前连接已经关闭
	if c.isClosed {
		return
	}

	c.isClosed = true

	// 调用开发者注册的 销毁连接之前 需要执行的业务 Hook 函数
	c.TCPServer.CallOnConnStop(c)

	// 关闭 socket 连接
	c.Conn.Close()
	// 告知 Writer 关闭
	c.ExitChan <- true

	// 将当前连接从 ConnMgr 中摘除掉
	c.TCPServer.GetConnMgr().Remove(c)

	// 回收资源，关闭 channel
	close(c.ExitChan)
	close(c.msgChan)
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

	// 将数据发送给 msgChan ，等于发给 StartWriter()
	c.msgChan <- binaryData
	return nil
}

// 初始化连接模块的方法
func NewConnection(server ziface.IServer, conn *net.TCPConn, connID uint32, msgHandler ziface.MsgHandle) *Connection {
	c := &Connection{
		TCPServer:  server,
		Conn:       conn,
		ConnID:     connID,
		MsgHandler: msgHandler,
		isClosed:   false,
		msgChan:    make(chan []byte),
		ExitChan:   make(chan bool, 1),
		property:   make(map[string]interface{}),
	}

	// 将 conn 加入到 ConnManager 中
	c.TCPServer.GetConnMgr().Add(c)
	return c
}

// 设置连接属性
func (c *Connection) SetProperty(key string, value string) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	c.property[key] = value
}

// 获取连接属性
func (c *Connection) GetProperty(key string) (interface{}, error) {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	// 读取属性
	if value, ok := c.property[key]; ok {
		return value, nil
	} else {
		return nil, errors.New("no property found. ")
	}
}

// 移除连接属性
func (c *Connection) RemoveProperty(key string) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	// 删除属性
	delete(c.property, key)
}
