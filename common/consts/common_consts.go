package consts

// 配置
const (
	ConfigPath                   = "assets/mock"
	ConfigNameProductConfig      = "product_config"
	ConfigNameProductSceneConfig = "product_scene_config"
	ConfigNameStrategyConfig     = "strategy_config"
)

// ActionExecutorType 动作执行器类型
type ActionExecutorType int32

// 动作类型枚举
const (
	ActionExecutorTypeDefault ActionExecutorType = 0 // 默认动作执行器
	ActionExecutorTypeUfs     ActionExecutorType = 1 // 写ufs的动作
)

// 规则类型枚举
const (
	RuleTypeExpression = 0 // 完整规则表达式
	RuleTypeGeneral    = 1 // 普通规则
	RuleTypeHandler    = 2 // 自定义规则
)

// 数据源枚举
const (
	DataSourceReq   = "req"
	DataSourceRedis = "redis"
	DataSourceUfs   = "ufs"
	DataSourceMysql = "mysql"
	DataSourceSys   = "sys"
)

// Redis数据源获取类型
const (
	RedisOperateExist string = "exit"  // 缓存key是否存在
	RedisOperateSetNx string = "setnx" // 设置缓存key
)

const (
	RedisCacheNotExist = 0 // 缓存不存在
	RedisCacheExist    = 1 // 缓存存在
)

// RuleEngineType 规则引擎类型
type RuleEngineType int

const (
	RuleEngineTypeGoValuate RuleEngineType = 0 // goValuate
)

// 特征值类型
const (
	FeatureValueTypeInt     string = "int"
	FeatureValueTypeFloat64 string = "float64"
	FeatureValueTypeString  string = "string"
)
