package advice

import "context"

type DefaultErrorHandler[T any] func(ctx context.Context, err error) T

func (s DefaultErrorHandler[T]) CanHandle(ctx context.Context, err error) bool {
	return true
}

func (s DefaultErrorHandler[T]) Handle(ctx context.Context, err error) T {
	return s(ctx, err)
}
