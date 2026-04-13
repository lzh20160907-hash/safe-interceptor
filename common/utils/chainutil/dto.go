package chainutil

import "log"

// HandlerChain 责任链包装
type HandlerChain[B any] struct {
	Handlers []HandlerDesc[B]   // 责任链
	opts     HandlerChainOption // 责任链配置
	curPos   int
	DataBus  B
}

// HandlerDesc 责任链节点
type HandlerDesc[B any] struct {
	Handle Handle[B] // 节点执行方法
	Name   string    // 节点名称
}

// HandlerChainOption 责任链配置
type HandlerChainOption struct {
	name        string      // 责任链名称
	printOnExec bool        // 	责任链执行时是否打印执行步骤，true-打印
	logger      *log.Logger // 责任链使用的日志log工具
}
