package ziface

/*
	封包、拆包模块
	直接面向 TCP 连接中的数据留，用于处理 TCP 粘包问题
*/

type IDataPack interface {
	// 获取包的头的长度方法
	GetHeadLen() uint32
	// 封包方法
	Pack(msg IMessage) ([]byte, error)
	// 拆包方法
	Unpack([]byte) (IMessage, error)
}
