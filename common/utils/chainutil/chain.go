package chainutil

import (
	"context"
	"errors"
	"log"
)

// =============================================责任链节点=============================================

// Handle 链操作
type Handle[B any] func(ctx context.Context, chain *HandlerChain[B]) error

// SimpleHandle 链节点执行方法
type SimpleHandle func(ctx context.Context) error

// NewHandlerChainWithoutBus 创建责任链，入参是责任链配置参数的方法
func NewHandlerChainWithoutBus(setFunc ...HandlerChainOptionSetFunc) *HandlerChain[error] {
	return NewHandlerChain(errors.New("没有设置数据总线的责任链"), setFunc...)
}

// NewHandlerChain 创建责任链，入参是责任链配置参数的方法
func NewHandlerChain[B any](dataBus B, setFunc ...HandlerChainOptionSetFunc) *HandlerChain[B] {
	option := HandlerChainOption{}
	for _, set := range setFunc {
		set(&option)
	}

	return &HandlerChain[B]{
		curPos:  0,
		opts:    option,
		DataBus: dataBus,
	}
}

// AddSimpleHandler 添加责任链节点
func (h *HandlerChain[B]) AddSimpleHandler(handle SimpleHandle, name string) *HandlerChain[B] {
	handlerDesc := newHandlerDesc(func(ctx context.Context, chain *HandlerChain[B]) error {
		err := handle(ctx)
		if err != nil {
			return err
		}
		return chain.next(ctx)
	}, name)

	h.Handlers = append(h.Handlers, *handlerDesc)
	return h
}

// newHandlerDesc 创建责任链节点
func newHandlerDesc[B any](handle Handle[B], name string) *HandlerDesc[B] {
	return &HandlerDesc[B]{
		Handle: handle,
		Name:   name,
	}
}

// Start 责任链开始执行
func (h *HandlerChain[B]) Start(ctx context.Context) error {
	return h.next(ctx)
}

// next 执行当前节点动作
func (h *HandlerChain[B]) next(ctx context.Context) error {
	if len(h.Handlers) == 0 || h.curPos >= len(h.Handlers) {
		return nil
	}

	// 当前节点
	curHandler := h.Handlers[h.curPos]
	h.curPos++
	if h.opts.printOnExec {
		h.opts.logger.Panicf("正在执行第 %v 个节点：%v", h.curPos, curHandler.Name)
	}

	// 执行当前节点动作
	err := curHandler.Handle(ctx, h)
	if err != nil {
		return err
	}

	return nil
}

// =============================================责任链配置=============================================

// HandlerChainOptionSetFunc 变更责任链配置方法
type HandlerChainOptionSetFunc func(*HandlerChainOption)

// WithName 设置责任链名称
func WithName(name string) HandlerChainOptionSetFunc {
	return func(option *HandlerChainOption) {
		option.name = name
	}
}

// WithLogger 设置责任链使用的日志log工具
func WithLogger(logger *log.Logger) HandlerChainOptionSetFunc {
	return func(option *HandlerChainOption) {
		option.logger = logger
	}
}

// WithPrintOnExec 设置责任链执行时是否打印执行步骤
func WithPrintOnExec(printOnExec bool) HandlerChainOptionSetFunc {
	return func(option *HandlerChainOption) {
		option.printOnExec = printOnExec
	}
}
