package znet

import (
	"errors"
	"fmt"
	"net"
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
}

// 定义当前客户端连接所绑定的 handle API，目前这个 handle 是写死的，以后优化应该由用户自定义 handle 方法
func CallBackToClient(conn *net.TCPConn, data []byte, cnt int) error {
	// 回显的业务
	fmt.Println("[Conn Handle] CallBackToClient ...")
	if _, err := conn.Write(data[:cnt]); err != nil {
		fmt.Println("write back buf err", err)
		return errors.New("CallBackToClient error")
	}
	return nil
}

// 启动服务器
func (s *Server) Start() {

	fmt.Printf("[Start] Server Listener at IP : %s, Port %d, is starting\n", s.Ip, s.Port)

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

				// 将处理新连接的业务方法和 conn 绑定，得到连接模块
				dealConn := NewConnection(conn, cid, CallBackToClient)
				cid++

				// 启动当前的连接业务处理
				go dealConn.Start()
			}
		}()
	}()
}

// 停止服务器
func (s *Server) Stop() {
	// TODO 将一些服务器资源、状态或者一些已经开辟的连接信息 停止或者回收。
}

// 运行服务器
func (s *Server) Serve() {
	s.Start()

	// TODO 启动服务器之后的额外业务

	// 阻塞状态
	select {}
}

// 初始化server模块的方法
func NewServer(name string) ziface.IServer {
	s := &Server{
		Name:      name,
		IpVersion: "tcp4",
		Ip:        "0.0.0.0",
		Port:      8999,
	}
	return s
}
