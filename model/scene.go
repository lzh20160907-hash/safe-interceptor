package model

// ProductScene 业务线拦截场景配置
type ProductScene struct {
	ProductId   string   `json:"product_id"`   // 业务线id
	ProductName string   `json:"product_name"` // 业务线
	Scenes      []*Scene `json:"scenes"`       // 拦截场景
}

// Scene 拦截场景
type Scene struct {
	SceneType      string            `json:"scene_type"`      // 拦截场景名称
	StrategyConfig []*StrategyConfig `json:"strategy_config"` // 拦截场景下的策略列表
}
