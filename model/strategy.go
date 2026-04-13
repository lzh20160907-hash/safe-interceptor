package model

type Strategy struct {
	StrategyName string    `json:"strategy_name"` // 拦截策略名称
	StrategyId   string    `json:"strategy_id"`   // 拦截策略id
	Rules        []*Rule   `json:"rules"`         // 规则配置
	Actions      []*Action `json:"actions"`       // 动作配置

	IsForced bool `json:"is_forced"` // 冗余字段，是否强拦截
}

// StrategyConfig 拦截场景策略配置
type StrategyConfig struct {
	StrategyId string     `json:"strategy_id"` // 策略id
	Priority   int        `json:"priority"`    // 策略优先级
	LimitConf  *LimitConf `json:"limit_conf"`  // 策略频控
	Toggles    *Toggles   `json:"toggles"`     // 策略灰度
}

// LimitConf 策略频控配置
type LimitConf struct {
	LimitKey    string `json:"limit_key"`    // 频控key
	LimitPeriod int32  `json:"limit_period"` // 频控时间
	LimitCount  int32  `json:"limit_count"`  // 频控阈值
}

// Toggles 策略灰度配置
type Toggles struct {
	ToggleKey string `json:"toggle_key"` // 灰度名
}
