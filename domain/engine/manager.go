package engine

import (
	"errors"
	"safe-interceptor/common/consts"
)

// engineMap 规则引擎map工厂
var engineMap = make(map[consts.RuleEngineType]func() Engine)

// SetEngine 把规则引擎放入工厂
func SetEngine(name consts.RuleEngineType, executor func() Engine) {
	engineMap[name] = executor
}

// GetEngine 根据规则引擎名称获取规则引擎
func GetEngine(name consts.RuleEngineType) (Engine, error) {
	newEngineFunc, ok := engineMap[name]
	if !ok {
		return nil, errors.New("engine not exist")
	}
	return newEngineFunc(), nil
}
