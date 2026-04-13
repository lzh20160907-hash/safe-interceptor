package strategyexecutor

import (
	"context"
	"safe-interceptor/model"
)

// IStrategyExecutor 策略执行接口
type IStrategyExecutor interface {
	// preExecute 前置
	preExecute(ctx context.Context) error
	// Execute 执行
	Execute(ctx context.Context) (map[string]*model.Strategy, error)
	// postExecute 后置
	postExecute(ctx context.Context, hitStrategyMap map[string]*model.Strategy) (map[string]*model.Strategy, error)
}
