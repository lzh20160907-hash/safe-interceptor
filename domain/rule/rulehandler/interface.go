package rulehandler

import (
	"context"
	"safe-interceptor/model"
)

// IHandler 自定义规则的处理器接口
type IHandler interface {
	// Support 是否支持处理
	Support(ctx context.Context, rule *model.Rule) bool

	// DoHandle 执行
	DoHandle(ctx context.Context, rule *model.Rule, featureValues map[string]map[string]interface{}) (error, map[string]interface{})
}
