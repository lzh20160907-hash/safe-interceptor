package actionexecutor

import (
	"context"
	"safe-interceptor/domain/databus"
	"safe-interceptor/model"
)

// IActionExecutor 动作执行接口
type IActionExecutor interface {
	// Support 是否支持
	Support(ctx context.Context, action *model.Action) bool

	// DoAction 动作执行
	DoAction(ctx context.Context, action *model.Action, dataBus *databus.BaseDataBus) (bool, error)
}
