package engine

import "context"

type Engine interface {
	// PreEvaluate 表达式前置执行
	PreEvaluate(ctx context.Context, decisionExpression string, tagValueMap map[string]interface{}) (bool, error)

	// Evaluate 表达式执行
	Evaluate(ctx context.Context, decisionExpression string, tagValueMap map[string]interface{}) (bool, error)
}
