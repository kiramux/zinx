package znet

import (
	"fmt"
	"strconv"
	"zinx/utils"
	"zinx/ziface"
)

/*
	消息处理模块的实现
*/

type MsgHandle struct {
	// 存放每个 MsgID 所对应的处理方法
	Apis map[uint32]ziface.IRouter
	// 包含“每个 Worker 读取任务的消息队列”的切片，用来放 Worker 的，里面的每个 channel 是对应 worker 的消息队列
	TaskQueue []chan ziface.IRequest
	// 业务工作 Worker 池的 Worker 数量
	WorkerPoolSize uint32
}

// 初始化/创建 MsgHandle 方法
func NewMsgHandle() *MsgHandle {
	return &MsgHandle{
		Apis:           make(map[uint32]ziface.IRouter),
		WorkerPoolSize: utils.GlobalObject.WorkerPoolSize, // 从全局配置中获取
		TaskQueue:      make([]chan ziface.IRequest, utils.GlobalObject.WorkerPoolSize),
	}
}

// 调度/执行对应的 Router 消息处理方法
func (mh *MsgHandle) DoMsgHandler(request ziface.IRequest) {
	// 1. 从 Request 中找到 msgID
	handler, ok := mh.Apis[request.GetMsgID()]
	if !ok {
		fmt.Println("api msgID = ", request.GetMsgID(), " is NOT FOUND! Need Register!")
		// 我认为这里不用返回，因为在 baseRouter 中已经定义过3种 handle 方法了，所以不会报错
	}
	// 2. 根据 MsgID 调度对应 router 的业务即可
	handler.PreHandle(request)
	handler.Handle(request)
	handler.PostHandle(request)
}

// 为消息添加具体的处理逻辑
func (mh *MsgHandle) AddRouter(msgID uint32, router ziface.IRouter) {
	// 1. 判断 当前 msg 绑定的 API 处理方法是否已经存在
	if _, ok := mh.Apis[msgID]; ok {
		// id 已经注册了
		panic("repeat api, msgID = " + strconv.Itoa(int(msgID)))
	}
	// 2. 添加 msg 与 API 的绑定关系
	mh.Apis[msgID] = router
	fmt.Println("Add api MsgID = ", msgID, " succ!")
}

// 启动一个 Worker 工作池 (开启工作池的动作只能发生一次，一个 Zinx 框架只能有一个 Worker 工作池)
func (mh *MsgHandle) StartWorkerPool() {
	// 根据 WorkerPoolSize 分别开启 Worker， 每个 Worker 用一个 go 来承载
	for i := 0; i < int(mh.WorkerPoolSize); i++ {
		// 一个 Worker 被启动
		// 1. 给当前的 Worker 对应的 Channel 消息队列  开辟空间.第 i 个 Worker 就用第 i 个 channel...
		mh.TaskQueue[i] = make(chan ziface.IRequest, utils.GlobalObject.MaxWorkerTaskLen)
		// 2. 启动当前的 Worker，阻塞地等待消息从 channel 中传递过来
		go mh.StartOneWorker(i, mh.TaskQueue[i])

	}
}

// 启动一个 Worker 工作流程。不对外暴露
func (mh *MsgHandle) StartOneWorker(workerID int, taskQueue chan ziface.IRequest) {
	fmt.Println("Worker ID =", workerID, " is started ...")

	// 不断地阻塞等待对应消息队列的消息
	for {
		select {
		// 如果有消息过来，出列的就是一个客户端的 Request ，执行当前 Request 所绑定的业务
		case request := <-taskQueue:
			mh.DoMsgHandler(request)
		}
	}
}

func (mh *MsgHandle) SendMsgToTaskQueue(request ziface.IRequest) {
	// 1. 将消息平均分配给不通过的 worker
	// 根据客户端建立的 ConnID 来分配

	connID := request.GetConnection().GetConnID()
	workerID := connID % mh.WorkerPoolSize
	fmt.Println("Add ConnID = ", connID,
		" request MsgID = ", request.GetMsgID(),
		" to WorkerID = ", workerID)

	// 2. 将消息发送给对应的 Worker 的 TaskQueue 即可
	mh.TaskQueue[workerID] <- request
}
