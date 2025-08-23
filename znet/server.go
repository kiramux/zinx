package znet

import (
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

		// 3. 阻塞地等待客户端连接，处理客户端连接业务（读写）

		go func() {
			for {
				conn, err := Listener.AcceptTCP()
				if err != nil {
					fmt.Println("Accept err: ", err)
					continue
				}

				// 已经与客户端建立连接，做一些业务，做一个最基本的最大为 512 字节长度的回显业务
				go func() {
					for {
						buf := make([]byte, 512)
						cnt, err := conn.Read(buf)
						if err != nil {
							fmt.Println("recv buf err: ", err)
							continue
						}
						fmt.Printf("recv client buf %s, cnt %d\n", buf, cnt)
						// 回显功能
						if _, err := conn.Write(buf[:cnt]); err != nil {
							fmt.Println("write back buf err: ", err)
							continue
						}
					}
				}()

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
