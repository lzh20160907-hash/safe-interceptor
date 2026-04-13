package databus

import (
	"safe-interceptor/model"
	"sync"
)

// BaseDataBus 基础数据总线
type BaseDataBus struct {
	BaseParam
	StrategyConfig    map[string]*model.StrategyConfig  // 当前场景下的策略id列表
	Strategies        []*model.Strategy                 // 策略配置列表
	HitStrategyMap    map[string]*model.Strategy        // 命中的策略配置列表
	RulesWithHandlers []*model.Rule                     // 自定义规则列表
	ApolloParam       map[string]string                 // 灰度参数
	FeaturesVariables map[string][]string               // 按数据源分组特征key，<dataSource, [featureKey列表]>
	FeatureValues     map[string]map[string]interface{} // 特征结果map，<dataSource, <featureKey, featureValue>>
	ResultData        []string                          // 拦截结果

	featureDataMutex *sync.RWMutex // 特征结果写入锁
	resultDataMutex  *sync.RWMutex // 拦截结果写入锁
}

type BaseParam struct {
	ProductId  int32  // 产品线
	SceneType  string // 拦截场景
	OrderId    string // 订单id
	UserId     string // 用户id
	AppVersion string // app版本
	RouteId    string // 路线id
}
