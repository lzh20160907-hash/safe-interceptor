package impl

import (
	"context"
	"errors"
	"safe-interceptor/common/consts"
	"safe-interceptor/domain/engine"

	"github.com/Knetic/govaluate"
)

type GoValuate struct{}

func init() {
	engine.SetEngine(consts.RuleEngineTypeGoValuate, newGoValuate)
}

func newGoValuate() engine.Engine {
	return &GoValuate{}
}

func (g *GoValuate) PreEvaluate(ctx context.Context, decisionExpression string, tagValueMap map[string]interface{}) (bool, error) {
	return true, nil
}

func (g *GoValuate) Evaluate(ctx context.Context, decisionExpression string, tagValueMap map[string]interface{}) (bool, error) {
	// 1.前置执行逻辑
	preEvaluateResult, err := g.PreEvaluate(ctx, decisionExpression, tagValueMap)
	if err != nil {
		return false, err
	}
	if !preEvaluateResult {
		return false, errors.New("govaluate pre evaluate failed")
	}

	// 2.加载表达式
	expression, err := govaluate.NewEvaluableExpression(decisionExpression)
	if err != nil {
		return false, err
	}

	// 3.执行表达式
	result, err := expression.Evaluate(tagValueMap)
	if err != nil {
		return false, err
	}
	if result == nil {
		return false, errors.New("govaluate evaluate result is nil")
	}

	// 4.判断执行结果
	if result.(bool) {
		return true, nil
	}

	return false, nil
}
