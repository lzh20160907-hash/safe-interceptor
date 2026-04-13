package advice

import "context"

type ErrorHandler[T any] interface {
	CanHandle(ctx context.Context, err error) bool
	Handle(ctx context.Context, err error) T
}
