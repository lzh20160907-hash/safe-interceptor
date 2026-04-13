package actionexecutor

import (
	"context"
	"errors"
	"log"
	"safe-interceptor/common/consts"
	"safe-interceptor/common/consts/publiclogconsts"
	"safe-interceptor/common/utils/publiclogutil"
	"safe-interceptor/domain/databus"
	"safe-interceptor/model"
)

var actionMap = make(map[consts.ActionExecutorType]IActionExecutor)

func init() {

}

// SingleActionExecute 单次动作执行
func SingleActionExecute(ctx context.Context, strategy *model.Strategy, action *model.Action, dataBus *databus.BaseDataBus) error {
	// 1.获取动作对应的执行器
	actionExecutor, exist := actionMap[action.ActionType]
	if !exist {
		publiclogutil.NewActionEvent(dataBus, strategy, action, publiclogconsts.ActionExecuteNotExist)
		return errors.New("动作执行器不存在")
	}

	// 2.执行动作

	// 是否异步动作
	isAsync := action.IsAsync

	if isAsync {
		// 2.1 异步执行
		go func(action *model.Action) {
			defer func() {
				if err := recover(); err != nil {
					log.Print("异步动作执行失败")
				}
			}()

			// 动作是否支持执行
			support := actionExecutor.Support(ctx, action)
			if !support {
				publiclogutil.NewActionEvent(dataBus, strategy, action, publiclogconsts.ActionExecuteNotSupport)
				log.Print("异步动作不支持执行")
			}

			doActionResult, err := actionExecutor.DoAction(ctx, action, dataBus)
			doStatus := publiclogconsts.ActionExecuteSuccess
			if err != nil || !doActionResult {
				log.Print("异步动作执行失败")
				doStatus = publiclogconsts.ActionExecuteFail
			}

			publiclogutil.NewActionEvent(dataBus, strategy, action, doStatus)
		}(action)
	} else {
		// 2.2 同步执行

		// 动作是否支持执行
		support := actionExecutor.Support(ctx, action)
		if !support {
			publiclogutil.NewActionEvent(dataBus, strategy, action, publiclogconsts.ActionExecuteNotSupport)
			log.Print("同步动作不支持执行")
		}

		doActionResult, err := actionExecutor.DoAction(ctx, action, dataBus)
		doStatus := publiclogconsts.ActionExecuteSuccess
		if err != nil || !doActionResult {
			log.Print("同步动作执行失败")
			doStatus = publiclogconsts.ActionExecuteFail
		}

		publiclogutil.NewActionEvent(dataBus, strategy, action, doStatus)
	}

	return nil
}
