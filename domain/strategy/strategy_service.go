package strategy

import (
	"context"
	"safe-interceptor/domain/strategy/strategyexecutor"
)

// StrategyService 策略service
type StrategyService struct {
	strategyExecutor strategyexecutor.IStrategyExecutor
}

// NewStrategyService 创建一个策略service
// strategyExecutor 策略执行器
func NewStrategyService(strategyExecutor strategyexecutor.IStrategyExecutor) *StrategyService {
	return &StrategyService{
		strategyExecutor: strategyExecutor,
	}
}

// ExecuteStrategies 策略执行
func (service *StrategyService) ExecuteStrategies(ctx context.Context) error {
	_, err := service.strategyExecutor.Execute(ctx)
	if err != nil {
		return err
	}

	return nil
}
