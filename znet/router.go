package znet

import "zinx/ziface"

// 实现 Router 时，先嵌入这个 BaseRouter 基类，然后根据需要，重写这个基类的方法就好了。
type BaseRouter struct{}

// 这里之所以 BaseRouter 的方法都为空
// 是因为有的 Router 不希望有 PreHandle 、 PostHandle 这两个业务
// 所以 Router 全部继承 BaseRouter 的好处就是，不需要实现 PreHandle 、 PostHandle

// 在处理 conn 业务之前的钩子方法 Hook
func (br *BaseRouter) PreHandle(request ziface.IRequest) {}

// 在处理 conn 业务时的主方法 Hook
func (br *BaseRouter) Handle(request ziface.IRequest) {}

// 在处理 conn 业务之后的钩子方法 Hook
func (br *BaseRouter) PostHandle(request ziface.IRequest) {}
