package publiclogutil

import (
	"context"
	"encoding/json"
	"log"
	"safe-interceptor/common/consts/publiclogconsts"
	"safe-interceptor/common/utils/convertutil"
	"safe-interceptor/domain/databus"
	"safe-interceptor/model"
)

// NewStrategyEvent 策略事件日志结构
func NewStrategyEvent(dataBus *databus.BaseDataBus, strategy *model.Strategy, strategyExecuteResult string) *InterceptorEventLog {
	// 1.是否是强制命中策略
	isForced := false
	if strategy.IsForced {
		isForced = true
	}

	// 2.特征值
	featureValueMapStr := ""
	featureValueMapBytes, err := json.Marshal(dataBus.FeatureValues)
	if err != nil {
		//
	} else {
		featureValueMapStr = string(featureValueMapBytes)
	}

	// 3. 动作
	actionListStr := ""
	actionBytes, err := json.Marshal(strategy.Actions)
	if err != nil {
		//
	} else {
		actionListStr = string(actionBytes)
	}

	strategyEvent := &InterceptorEventLog{
		UserId:    dataBus.UserId,
		OrderId:   dataBus.OrderId,
		RouteId:   dataBus.RouteId,
		ProductId: convertutil.TransToString(dataBus.ProductId),

		EventType: publiclogconsts.InterceptorEventLogTypeStrategy,

		SceneType:       dataBus.SceneType,
		StrategyId:      strategy.StrategyId,
		StrategyName:    strategy.StrategyName,
		FeatureValueMap: featureValueMapStr,
		ExecuteResult:   strategyExecuteResult,
		ActionList:      actionListStr,

		IsForced: convertutil.TransToString(isForced),
	}

	return strategyEvent
}

// NewActionEvent 动作事件日志结构
func NewActionEvent(dataBus *databus.BaseDataBus, strategy *model.Strategy, action *model.Action, actionExecuteResult string) *InterceptorEventLog {
	actionStr := ""
	actionBytes, err := json.Marshal(action)
	if err != nil {
		//
	} else {
		actionStr = string(actionBytes)
	}

	actionEvent := &InterceptorEventLog{
		UserId:    dataBus.UserId,
		OrderId:   dataBus.OrderId,
		RouteId:   dataBus.RouteId,
		ProductId: convertutil.TransToString(dataBus.ProductId),

		EventType: publiclogconsts.InterceptorEventLogTypeAction,

		SceneType:     dataBus.SceneType,
		StrategyId:    strategy.StrategyId,
		StrategyName:  strategy.StrategyName,
		Action:        actionStr,
		ExecuteResult: actionExecuteResult,
	}

	return actionEvent
}

// PublicLog 打印日志
func (eventLog *InterceptorEventLog) PublicLog(ctx context.Context) {
	log.Printf("interceptor-event-log||event={%v}", eventLog)
}
