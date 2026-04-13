package rulehandler

import "fmt"

// handlerMap handler工厂，key：handler名称，value：handler构造方法
var handlerMap = make(map[string]func() IHandler)

// setHandler 设置handler子类的构造方法
func setHandler(name string, handler func() IHandler) {
	handlerMap[name] = handler
}

// GetHandler 根据handler名字，获取handler实例
func GetHandler(name string) (IHandler, error) {
	if handler, ok := handlerMap[name]; ok {
		return handler(), nil
	}

	return nil, fmt.Errorf("自定义规则handler未找到：%v", name)
}
