package databus

import "context"

// IBaseDataBus 初始化数据总线相关接口
type IBaseDataBus interface {
	// initParam 根据请求入参处理基础数据
	initParam(ctx context.Context) error

	// initSceneParam 加载当前场景下的策略id列表，并判断灰度进行过滤等
	initSceneParam(ctx context.Context) error

	// initStrategyParam 加载过滤后的详细策略配置
	initStrategyParam(ctx context.Context) error

	// initFeatureVariables 根据策略配置的规则初始化所需特征-特征key前置处理
	initFeatureVariables(ctx context.Context) error

	// initDependencyData 根据策略配置的规则初始化所需特征-获取对应的特征值
	initDependencyData(ctx context.Context) error

	// initSysFeature 初始化一些系统特征，如当前时间等
	initSysFeature(ctx context.Context) error

	// appendFeatureResult 追加特征值
	appendFeatureResult(ctx context.Context, dataSource string, data map[string]interface{}) error

	// AppendResultData 追加最终结果列表
	AppendResultData(ctx context.Context, result string) error
}
