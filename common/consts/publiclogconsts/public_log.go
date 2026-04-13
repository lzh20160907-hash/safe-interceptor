package publiclogconsts

// 拦截事件日志类型枚举
const (
	InterceptorEventLogTypeStrategy = "StrategyLog" // 策略
	InterceptorEventLogTypeRule     = "RuleLog"     // 规则
	InterceptorEventLogTypeAction   = "ActionLog"   // 动作
)

// 策略命中类型枚举
const (
	StrategyNotHit   = "0" // 策略未命中
	StrategyHit      = "1" // 策略命中
	StrategyWhiteHit = "2" // 策略白名单方式命中

	StrategyExpressionError        = "3" // 策略规则表达式错误
	StrategyFeatureValueError      = "4" // 策略特征值异常
	StrategyRuleEngineExecuteError = "5" // 规则引擎执行异常
)

// 动作执行结果类型枚举
const (
	ActionExecuteFail    = "0" // 动作执行失败
	ActionExecuteSuccess = "1" // 动作执行成功

	ActionExecuteNotExist   = "2" // 动作执行器不存在
	ActionExecuteNotSupport = "3" // 动作执行器不存在
)
