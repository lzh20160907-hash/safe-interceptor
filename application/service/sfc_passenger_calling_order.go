package service

import (
	"context"
	"log"
	"safe-interceptor/domain/action"
	"safe-interceptor/domain/databus"
	"safe-interceptor/domain/strategy"
	"safe-interceptor/domain/strategy/strategyexecutor"
	"safe-interceptor/reqresp"
)

type SfcPassengerCallingOrder struct {
}

func NewSfcPassengerCallingOrder() *SfcPassengerCallingOrder {
	return new(SfcPassengerCallingOrder)
}

func (s *SfcPassengerCallingOrder) SfcPassengerCallingOrder(ctx context.Context, req *reqresp.SfcPassengerCallingOrderReq) *reqresp.SfcPassengerCallingOrderResp {
	// 1.参数验证

	// 2.初始化数据总线
	dataBus, err := databus.NewSfcPassengerCallingOrderDataBus(ctx, req)
	if err != nil {
		log.Print("初始化数据总线失败")
		return nil
	}

	// 3.执行策略
	err = strategy.NewStrategyService(strategyexecutor.NewDefaultExecutor(&dataBus.BaseDataBus)).ExecuteStrategies(ctx)
	if err != nil {
		log.Print("策略执行失败")
		return nil
	}

	// 4.执行动作
	err = action.NewActionService(&dataBus.BaseDataBus).ExecuteActions(ctx)
	if err != nil {
		log.Print("动作执行失败")
		return nil
	}

	// 5.构建返回值
	return &reqresp.SfcPassengerCallingOrderResp{}
}
