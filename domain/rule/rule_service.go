package rule

import (
	"context"
	"safe-interceptor/common/consts"
	"safe-interceptor/common/utils/convertutil"
	"safe-interceptor/domain/databus"
	"safe-interceptor/domain/engine"
	"safe-interceptor/model"
)

type Service struct {
	ruleEngineType consts.RuleEngineType
	dataBus        databus.BaseDataBus
}

func NewRuleService(ruleEngineType consts.RuleEngineType, dataBus *databus.BaseDataBus) *Service {
	return &Service{
		ruleEngineType: ruleEngineType,
		dataBus:        *dataBus,
	}
}

// GetRuleExpression 从规则中获取完整表达式
func (s *Service) GetRuleExpression(ctx context.Context, rules []*model.Rule) (string, error) {
	for _, rule := range rules {
		if rule.RuleType == consts.RuleTypeExpression {
			return rule.Expression, nil
		}
	}

	return "", nil
}

// RuleValueParse 规则变量值转化，将特征值转化为配置的类型
func (s *Service) RuleValueParse(ctx context.Context, strategy *model.Strategy, dataSourceFeatureValueMap map[string]map[string]interface{}) (map[string]interface{}, error) {
	featureValueMap := make(map[string]interface{})

	for _, rule := range strategy.Rules {
		if rule.RuleType == consts.RuleTypeExpression {
			// 完整规则表达式，略过
			continue
		}

		// 数据源
		dataSource := rule.DataSource
		// 特征key
		featureKey := rule.FeatureKey
		// 原始特征值
		originalFeatureValue := dataSourceFeatureValueMap[rule.DataSource][featureKey]

		if originalFeatureValue == nil || originalFeatureValue == "" {
			featureValueMap[dataSource+"."+featureKey] = originalFeatureValue
			continue
		}

		// 转化特征值类型
		switch rule.ValueType {
		case consts.FeatureValueTypeInt:
			toInt64, err := convertutil.TransToInt64(originalFeatureValue)
			if err != nil {
				return nil, err
			}

			featureValueMap[dataSource+"."+featureKey] = toInt64
			dataSourceFeatureValueMap[dataSource][featureKey] = toInt64
		case consts.FeatureValueTypeFloat64:
			toFloat64, err := convertutil.TransToFloat64(originalFeatureValue)
			if err != nil {
				return nil, err
			}

			featureValueMap[dataSource+"."+featureKey] = toFloat64
			dataSourceFeatureValueMap[dataSource][featureKey] = toFloat64
		case consts.FeatureValueTypeString:
			toString := convertutil.TransToString(originalFeatureValue)

			featureValueMap[dataSource+"."+featureKey] = toString
			dataSourceFeatureValueMap[dataSource][featureKey] = toString
		default:
			featureValueMap[dataSource+"."+featureKey] = originalFeatureValue
		}
	}

	return featureValueMap, nil
}

// ExecuteExpression 执行规则表达式
func (s *Service) ExecuteExpression(ctx context.Context, strategyId string, ruleExpression string, featureValueMap map[string]interface{}) (bool, error) {
	// 1.获取对应的规则引擎
	selectEngine, err := engine.GetEngine(s.ruleEngineType)
	if err != nil {
		return false, err
	}

	// 2.执行规则引擎
	result, err := selectEngine.Evaluate(ctx, ruleExpression, featureValueMap)
	if err != nil {
		return false, err
	}

	// todo 3.规则执行日志

	return result, nil
}
