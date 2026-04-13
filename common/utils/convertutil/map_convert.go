package convertutil

import (
	"math"
	"reflect"
	"strings"
)

// StructToMap 结构体转map
func StructToMap(obj interface{}) map[string]interface{} {
	objValue := reflect.Indirect(reflect.ValueOf(obj))
	result := make(map[string]interface{})
	if objValue.Kind() != reflect.Ptr && objValue.Kind() != reflect.Struct {
		// 暂不支持slice,map等字段
		return result
	}
	for i := 0; i < objValue.NumField(); i++ {
		field := objValue.Type().Field(i)
		tag := processJsonTag(field)
		fieldValue := objValue.Field(i)
		if fieldValue.Kind() == reflect.Struct {
			nestedMap := StructToMap(fieldValue.Addr().Interface())
			for key, val := range nestedMap {
				result[tag+"."+key] = val
			}
		} else if fieldValue.Kind() == reflect.Ptr && !fieldValue.IsNil() {
			indirect := reflect.Indirect(reflect.ValueOf(fieldValue.Interface()))
			success, value := processGeneralKind(indirect)
			if success {
				result[tag] = value
				continue
			}
			// Handle pointer type fields
			nestedMap := StructToMap(fieldValue.Interface())
			for key, val := range nestedMap {
				result[tag+"."+key] = val
			}
		} else {
			result[tag] = fieldValue.Interface()
		}
	}

	return result
}

// processJsonTag 过滤出需要的tag，有的tag会标记`json:"common_params,omitempty"`,我们只需要common_params
func processJsonTag(field reflect.StructField) string {
	tag := field.Tag.Get("json")
	if tag == "" {
		// 没有tag则取name，首字母小写，注意大写首字母会导致govaluate解析失败
		return strings.ToLower(field.Name[:1]) + field.Name[1:]
	}
	contains := strings.Contains(tag, ",")
	if !contains {
		return tag
	}
	index := strings.Index(tag, ",")
	return tag[0:index]
}

// processGeneralKind 处理一般数据类型
func processGeneralKind(value reflect.Value) (bool, interface{}) {
	kind := value.Kind()
	switch kind {
	case reflect.Bool:
		return true, value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return true, value.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true, value.Uint()
	case reflect.Float32, reflect.Float64:
		return true, math.Float64bits(value.Float())
	case reflect.String:
		return true, value.String()
	default:
		return false, nil
	}
}

// MergeMaps 合并map
func MergeMaps(maps ...map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}
