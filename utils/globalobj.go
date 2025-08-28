package utils

import (
	"encoding/json"
	"os"
	"zinx/ziface"
)

/*
	存储一切有关 Zinx框架的全局参数，供其他模块使用
	一些参数是可以通过 zinx.json 由用户配置
*/

type Globalobj struct {

	/*
		Server
	*/
	TcpServer ziface.IServer // 当前 Zinx 全局的 Server 对象
	Host      string         // 当前服务器主机监听的 IP
	TcpPort   int            // 当前服务器主机监听的端口
	Name      string         // 当前服务器的名称

	/*
		Zinx
	*/
	Version        string // 当前 Zinx 的版本号
	MaxConn        int    // 当前服务器主机允许的最大连接数
	MaxPackageSize uint32 // 当前 Zinx 框架数据包的最大值
}

/*
定义一个全局的对外 Globalobj
*/
var GlobalObject *Globalobj

/*
	从 zinx.json 去加载用于自定义的参数
*/

func (g *Globalobj) Reload() {
	data, err := os.ReadFile("conf/zinx.json")
	if err != nil {
		panic(err)
	}
	// 将 JSON 文件数据解析到 struct 中
	err = json.Unmarshal(data, &GlobalObject)
	if err != nil {
		panic(err)
	}
}

/*
提供一个 init 方法，初始化当前的 GlobalObject
*/
func init() {
	// 如果配置文件不存在，默认加载的值
	GlobalObject = &Globalobj{
		Name:           "ZinxServerApp",
		Version:        "V0.4",
		Host:           "0.0.0.0",
		TcpPort:        8999,
		MaxConn:        1000,
		MaxPackageSize: 4096,
	}

	// 尝试从 conf/zinx.json 加载一些用户自定义的参数
	// GlobalObject.Reload()
}
