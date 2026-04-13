package advice

import (
	"context"
	"errors"
)

/**
参考java @ControllerAdvice写法
*/

type CompositeErrorHandler[T any] struct {
	handlers       []ErrorHandler[T]
	defaultHandler ErrorHandler[T]
}

func NewCompositeErrorHandler[T any]() *CompositeErrorHandler[T] {
	return &CompositeErrorHandler[T]{}
}

func (s *CompositeErrorHandler[T]) SetDefaultHandler(handler DefaultErrorHandler[T]) *CompositeErrorHandler[T] {
	s.defaultHandler = handler
	return s
}

func (s *CompositeErrorHandler[T]) AddHandler(handler ErrorHandler[T]) *CompositeErrorHandler[T] {
	s.handlers = append(s.handlers, handler)
	return s
}

func (s *CompositeErrorHandler[T]) Handle() func(context.Context, error) T {
	return func(ctx context.Context, err error) T {
		for _, handler := range s.handlers {
			if handler.CanHandle(ctx, err) {
				return handler.Handle(ctx, err)
			}
		}
		return s.defaultHandler.Handle(ctx, err)
	}
}

type ConcreteErrorHandler[T any] struct {
	err     error
	handler func(context.Context, error) T
}

func NewConcreteErrorHandler[T any](err error, handler func(context.Context, error) T) ConcreteErrorHandler[T] {
	return ConcreteErrorHandler[T]{
		err:     err,
		handler: handler,
	}
}

func (s ConcreteErrorHandler[T]) CanHandle(ctx context.Context, err error) bool {
	return errors.Is(err, s.err)
}

func (s ConcreteErrorHandler[T]) Handle(ctx context.Context, err error) T {
	return s.handler(ctx, err)
}
