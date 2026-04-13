package placeholderutil

import (
	"fmt"
	"regexp"
	"safe-interceptor/common/utils/convertutil"
	"strings"
)

// ContainsPlaceholder 是否包含占位符
func ContainsPlaceholder(data string) bool {
	reg := regexp.MustCompile(`{{(?s:(.*?))}}`)
	if reg == nil {
		return false
	}
	return reg.MatchString(data)
}

// ReplacePlaceholder 替换占位符
func ReplacePlaceholder(data string, featureValues map[string]map[string]interface{}) (string, error) {
	reg := regexp.MustCompile(`{{(?s:(.*?))}}`)
	if reg == nil {
		return "", fmt.Errorf("regex compile error ,data =%s", data)
	}
	result := reg.FindAllStringSubmatch(data, -1)
	if result == nil {
		return data, nil
	}
	replacedResult := data
	for _, text := range result {
		variable := text[1]
		if contains := strings.Contains(variable, "."); !contains {
			return "", fmt.Errorf("placeholder value config err ,variable =%s", variable)
		}
		index := strings.Index(variable, ".")
		// 占位符需要按照固定格式配置 数据源.字段名称 例：order.orderId
		if valuesWithSource, exist := featureValues[variable[0:index]]; exist {
			featureValue := valuesWithSource[variable[index+1:]]
			replacedResult = strings.ReplaceAll(replacedResult, text[0], convertutil.TransToString(featureValue))
		} else {
			return "", fmt.Errorf("feature value not exist ,variable=%v,value=%v", variable, featureValues)
		}
	}
	return replacedResult, nil
}
