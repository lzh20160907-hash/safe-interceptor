package actionexecutor

import (
	"context"
	"encoding/json"
	"errors"
	"safe-interceptor/common/consts"
	"safe-interceptor/common/utils/placeholderutil"
	"safe-interceptor/domain/databus"
	"safe-interceptor/model"
)

type DefaultActionExecutor struct{}

func NewDefaultActionExecutor() *DefaultActionExecutor {
	return &DefaultActionExecutor{}
}

func (e *DefaultActionExecutor) Support(ctx context.Context, action *model.Action) bool {
	return action.ActionType == consts.ActionExecutorTypeDefault
}

func (e *DefaultActionExecutor) DoAction(ctx context.Context, action *model.Action, dataBus *databus.BaseDataBus) (bool, error) {
	// 1.动作内容为空
	if action.Content == nil {
		return true, nil
	}

	// 2.转换响应内容
	contentBytes, err := json.Marshal(action.Content)
	if err != nil {
		return false, err
	}
	contentStr := string(contentBytes)

	// 3.占位符替换
	replacePlaceholder, err := placeholderutil.ReplacePlaceholder(contentStr, dataBus.FeatureValues)
	if err != nil {
		return false, err
	}

	// 4.校验是否替换失败
	isValid := placeholderutil.ContainsPlaceholder(replacePlaceholder)
	if !isValid {
		return false, errors.New("占位符未替换完成")
	}

	// 5.将结果数据放入dataBus
	err = dataBus.AppendResultData(ctx, replacePlaceholder)
	if err != nil {
		return false, err
	}

	return true, nil
}
