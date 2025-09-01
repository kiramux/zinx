package ziface

/*
	消息管理抽象层
*/

type MsgHandle interface {
	// 调度/执行对应的 Router 消息处理方法
	DoMsgHandler(request IRequest)
	// 为消息添加具体的处理逻辑
	AddRouter(msgID uint32, router IRouter)
	// 启动 Worker 工作池
	StartWorkerPool()
}
