package model

import "safe-interceptor/common/consts"

// Action 动作配置
type Action struct {
	ActionType consts.ActionExecutorType `json:"action_type"` // 动作执行器类型
	Priority   int32                     `json:"priority"`    // 动作执行优先级
	Content    interface{}               `json:"content"`     // 动作内容，例如响应中的数据
	IsAsync    bool                      `json:"is_async"`    // 是否是异步动作

	StrategyId string `json:"strategy_id"` // 冗余字段，策略id
}
