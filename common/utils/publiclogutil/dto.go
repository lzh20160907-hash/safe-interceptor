package publiclogutil

// InterceptorEventLog 拦截事件日志结构
type InterceptorEventLog struct {
	UserId    string `json:"user_id,omitempty"`    // 用户uid
	OrderId   string `json:"order_id,omitempty"`   // 订单id
	RouteId   string `json:"route_id,omitempty"`   // 路线id
	ProductId string `json:"product_id,omitempty"` // 业务线

	EventType string `json:"event_type,omitempty"` // 拦截日志类型

	SceneType       string `json:"scene_type,omitempty"`        // 拦截场景
	StrategyId      string `json:"strategy_id,omitempty"`       // 策略id
	StrategyName    string `json:"strategy_name,omitempty"`     // 策略名称
	Expression      string `json:"expression,omitempty"`        // 策略完整规则表达式
	FeatureValueMap string `json:"feature_value_map,omitempty"` // 策略所有特征值
	ExecuteResult   string `json:"execute_result,omitempty"`    // 策略执行结果
	ActionList      string `json:"action_list,omitempty"`       // 策略动作列表
	Action          string `json:"action,omitempty"`            // 当前执行动作

	FilteredStatus string `json:"filtered_status,omitempty"`
	IsForced       string `json:"is_forced,omitempty"`
}
