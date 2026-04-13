package model

type Rule struct {
	RuleType   int         `json:"rule_type"`   // 规则类型，0-包含完整表达式，1-普通规则（使用通用handler处理特征），2-自定义规则（自定义handler处理特征）
	DataSource string      `json:"data_source"` // 特征数据来源
	FeatureKey string      `json:"feature_key"` // 特征key
	Comparator string      `json:"comparator"`  // 表达
	Value      interface{} `json:"value"`       // 特征命中值
	ValueType  string      `json:"value_type"`  // 特征值类型
	RuleParams string      `json:"rule_params"` // 自定义规则的扩展参数，json格式
	Handlers   string      `json:"handlers"`    // 自定义规则的算子名称
	Expression string      `json:"expression"`  // 完整表达式
}
