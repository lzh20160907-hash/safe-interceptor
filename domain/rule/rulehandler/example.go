package rulehandler

import (
	"context"
	"safe-interceptor/model"
)

// exampleHandler 自定义handler示例
type exampleHandler struct{}

func init() {
	setHandler("exampleHandler", newExampleHandler)
}

func newExampleHandler() IHandler {
	return &exampleHandler{}
}

func (handler *exampleHandler) Support(ctx context.Context, rule *model.Rule) bool {
	return true
}

func (handler *exampleHandler) DoHandle(ctx context.Context, rule *model.Rule, featureValues map[string]map[string]interface{}) (error, map[string]interface{}) {
	return nil, nil
}
