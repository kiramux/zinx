package znet

import (
	"fmt"
	"net"
	"zinx/utils"
	"zinx/ziface"
)

// iServer 的接口实现，定义一个 Server 的服务器模块
type Server struct {
	// 服务器名称
	Name string
	// 服务器绑定的 ip 版本
	IpVersion string
	// 服务器监听的 ip
	Ip string
	// 服务器监听的端口
	Port int
	// 当前 server 的消息管理模块，用来绑定 MsgID 和对应的处理业务 API 关系
	MsgHandler ziface.MsgHandle
	// 该 server 的连接管理器
	ConnMgr ziface.IConnManager
	// 该 Server 创建连接之后自动调用 Hook 函数 --OnConnStart
	OnConnStart func(conn ziface.IConnection)
	// 该 Server 销毁连接之后自动调用 Hook 函数 --OnConnStop
	OnConnStop func(conn ziface.IConnection)
}

// 启动服务器
func (s *Server) Start() {
	fmt.Printf("[Zinx] Server Name: %s, listener at IP: %s, Port: %d is starting\n",
		s.Name, s.Ip, s.Port)
	fmt.Printf("[Zinx] Version %s, MaxConn: %d, MaxPackageSize: %d\n",
		utils.GlobalObject.Version,
		utils.GlobalObject.MaxConn,
		utils.GlobalObject.MaxPackageSize)

	// 0. 开启消息队列及 Worker 工作流（不需要用 go ）
	s.MsgHandler.StartWorkerPool()

	go func() {
		// 1. 获取一个 TCP 的 Addr

		addr, err := net.ResolveTCPAddr(s.IpVersion, fmt.Sprintf("%s:%d", s.Ip, s.Port))
		if err != nil {
			fmt.Println("resolve tcp addr err: ", err)
			return
		}

		// 2. 监听服务器的地址
		Listener, err := net.ListenTCP(s.IpVersion, addr)
		if err != nil {
			fmt.Println("listen ", s.IpVersion, "err: ", err)
			return
		}
		fmt.Println("start Zinx server succ, ", s.Name, "succ, Listening...")
		var cid uint32 = 0

		// 3. 阻塞地等待客户端连接，处理客户端连接业务（读写）

		go func() {
			for {
				conn, err := Listener.AcceptTCP()
				if err != nil {
					fmt.Println("Accept err: ", err)
					continue
				}

				// 判断当前的连接数量是否已经超出最大值 MaxConn ，如果超过则关闭新的连接
				if s.ConnMgr.Len() >= utils.GlobalObject.MaxConn {
					// TODO 给客户端响应一个超出最大连接的错误包
					fmt.Println("Too many Connections, MaxConn = ", utils.GlobalObject.MaxConn)
					conn.Close()
					continue
				}

				// 将处理新连接的业务方法和 conn 绑定，得到连接模块
				dealConn := NewConnection(s, conn, cid, s.MsgHandler)
				cid++

				// 启动当前的连接业务处理
				go dealConn.Start()
			}
		}()
	}()
}

// 停止服务器
func (s *Server) Stop() {
	// 将一些服务器资源、状态或者一些已经开辟的连接信息 停止或者回收。
	fmt.Println("[STOP] Zinx server name", s.Name)
	s.ConnMgr.ClearConn()
}

// 运行服务器
func (s *Server) Serve() {
	s.Start()

	// TODO 启动服务器之后的额外业务

	// 阻塞状态
	select {}
}

func (s *Server) AddRouter(msgID uint32, router ziface.IRouter) {
	s.MsgHandler.AddRouter(msgID, router)
	fmt.Println("Add Router Succ!!")
}

func (s *Server) GetConnMgr() ziface.IConnManager {
	return s.ConnMgr
}

// 初始化server模块的方法
func NewServer(name string) ziface.IServer {
	s := &Server{
		Name:       utils.GlobalObject.Name,
		IpVersion:  "tcp4",
		Ip:         utils.GlobalObject.Host,
		Port:       utils.GlobalObject.TcpPort,
		MsgHandler: NewMsgHandle(),
		ConnMgr:    NewConnManager(),
	}
	return s
}

// 注册 OnConnStart 钩子函数的方法
func (s *Server) SetOnConnStart(hookFunc func(conn ziface.IConnection)) {
	s.OnConnStart = hookFunc
}

// 注册 OnConnStop 钩子函数的方法
func (s *Server) SetOnConnStop(hookFunc func(conn ziface.IConnection)) {
	s.OnConnStop = hookFunc
}

// 调用 OnConnStart 钩子函数的方法
func (s *Server) CallOnConnStart(conn ziface.IConnection) {
	if s.OnConnStart != nil {
		fmt.Println("-----> Call OnConnStart() ...")
		s.OnConnStart(conn)
	}
}

// 调用 OnConnStop 钩子函数的方法
func (s *Server) CallOnConnStop(conn ziface.IConnection) {
	if s.OnConnStop != nil {
		fmt.Println("-----> Call OnConnStop() ...")
		s.OnConnStop(conn)
	}
}
