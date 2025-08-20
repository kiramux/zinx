package znet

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

}

// 停止服务器
func (s *Server) Stop() {

}

// 运行服务器
func (s *Server) Serve() {

}
