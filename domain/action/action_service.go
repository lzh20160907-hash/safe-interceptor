package action

import (
	"context"
	"errors"
	"log"
	"safe-interceptor/domain/action/actionexecutor"
	"safe-interceptor/domain/databus"
	"sort"
)

// ActionService 动作service
type ActionService struct {
	dataBus *databus.BaseDataBus
}

// NewActionService 创建一个动作service
func NewActionService(dataBus *databus.BaseDataBus) *ActionService {
	return &ActionService{
		dataBus: dataBus,
	}
}

// ExecuteActions 批量执行动作
func (s *ActionService) ExecuteActions(ctx context.Context) error {
	for _, strategy := range s.dataBus.HitStrategyMap {
		if strategy.Actions == nil || len(strategy.Actions) == 0 {
			return errors.New("策略没有配置动作")
		}

		// 1.动作优先级排序
		sortAction := strategy.Actions
		sort.SliceStable(sortAction, func(i, j int) bool {
			return sortAction[i].Priority < sortAction[j].Priority
		})

		// 2.循环调度执行动作
		for _, action := range sortAction {
			err := actionexecutor.SingleActionExecute(ctx, strategy, action, s.dataBus)
			if err != nil {
				log.Print("动作执行失败")
				// 这里只会返回同步动作的err，同步动作只要失败一个，就结束
				return err
			}
		}
	}

	return nil
}
