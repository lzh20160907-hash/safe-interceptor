package errorconts

import "errors"

const (
	ErronOk                   = 0   // 执行成功
	ErronInitDataBusError     = 501 // 初始化数据总线失败
	ErronStrategyExecuteError = 502 // 策略执行失败
	ErronActionExecuteError   = 503 // 动作执行失败
)

var Msg = map[int]string{
	ErronOk:                   "成功",
	ErronInitDataBusError:     "初始化数据总线失败",
	ErronStrategyExecuteError: "策略执行失败",
	ErronActionExecuteError:   "动作执行失败",
}

var (
	InitDataBusError     = errors.New(Msg[ErronInitDataBusError])
	StrategyExecuteError = errors.New(Msg[ErronStrategyExecuteError])
	ActionExecuteError   = errors.New(Msg[ErronActionExecuteError])
)
