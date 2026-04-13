package strategyexecutor

import (
	"context"
	"log"
	"safe-interceptor/common/consts"
	"safe-interceptor/common/consts/publiclogconsts"
	"safe-interceptor/common/utils/publiclogutil"
	"safe-interceptor/domain/databus"
	"safe-interceptor/domain/rule"
	"safe-interceptor/model"
)

type DefaultExecutor struct {
	dataBus *databus.BaseDataBus
}

func NewDefaultExecutor(dataBus *databus.BaseDataBus) *DefaultExecutor {
	return &DefaultExecutor{dataBus: dataBus}
}

func (e *DefaultExecutor) preExecute(ctx context.Context) error {
	return nil
}

func (e *DefaultExecutor) Execute(ctx context.Context) (map[string]*model.Strategy, error) {
	// 1.前置
	err := e.preExecute(ctx)
	if err != nil {
		log.Println("默认执行器前置执行失败")
		return nil, err
	}

	// 2.规则执行

	// 命中的策略
	hitStrategyMap := make(map[string]*model.Strategy)
	strategies := e.dataBus.Strategies
	if strategies == nil || len(strategies) == 0 {
		// 没有策略
		return hitStrategyMap, nil
	}
	// 规则引擎
	ruleEngine := rule.NewRuleService(consts.RuleEngineTypeGoValuate, e.dataBus)
	// 遍历策略，挨个用规则引擎执行判定是否命中
	for _, strategy := range strategies {
		// 2.1 策略白名单
		whiteAllow := false
		if whiteAllow {
			// 命中白名单
			publiclogutil.NewStrategyEvent(e.dataBus, strategy, publiclogconsts.StrategyWhiteHit).PublicLog(ctx)
			hitStrategyMap[strategy.StrategyId] = strategy
			continue
		}

		// 2.2 获取完整规则表达式
		ruleExpression, err := ruleEngine.GetRuleExpression(ctx, strategy.Rules)
		if err != nil || ruleExpression == "" {
			log.Print("策略规则异常")
			publiclogutil.NewStrategyEvent(e.dataBus, strategy, publiclogconsts.StrategyExpressionError).PublicLog(ctx)
			continue
		}

		// 2.3 转化规则所需特征类型
		featureValueMap, err := ruleEngine.RuleValueParse(ctx, strategy, e.dataBus.FeatureValues)
		if err != nil {
			log.Print("策略特征值异常")
			publiclogutil.NewStrategyEvent(e.dataBus, strategy, publiclogconsts.StrategyFeatureValueError).PublicLog(ctx)
			continue
		}

		// 2.4 执行规则引擎，判定策略是否命中
		ruleEngineExecuteResult, err := ruleEngine.ExecuteExpression(ctx, strategy.StrategyId, ruleExpression, featureValueMap)
		if err != nil {
			log.Print("规则引擎执行异常")
			publiclogutil.NewStrategyEvent(e.dataBus, strategy, publiclogconsts.StrategyRuleEngineExecuteError).PublicLog(ctx)
			continue
		}

		// 2.5 判断是否命中策略
		hitStatus := publiclogconsts.StrategyNotHit
		if ruleEngineExecuteResult {
			// 命中
			hitStatus = publiclogconsts.StrategyHit
			hitStrategyMap[strategy.StrategyId] = strategy
		}
		publiclogutil.NewStrategyEvent(e.dataBus, strategy, hitStatus).PublicLog(ctx)
	}

	// 3.后置
	hitStrategyMapPost, err := e.postExecute(ctx, hitStrategyMap)
	if err != nil {
		return nil, err
	}

	// 4.将命中策略结果放入dataBus
	e.dataBus.HitStrategyMap = hitStrategyMapPost
	return hitStrategyMap, nil
}

func (e *DefaultExecutor) postExecute(ctx context.Context, hitStrategyMap map[string]*model.Strategy) (map[string]*model.Strategy, error) {
	return hitStrategyMap, nil
}
