package assembler

import (
	"context"
	"safe-interceptor/common/advice"
	"safe-interceptor/common/consts/errorconts"
	"safe-interceptor/reqresp"
)

var HandleError = advice.NewCompositeErrorHandler[*reqresp.SfcPassengerCallingOrderResp]().
	SetDefaultHandler(defaultHandleError).
	AddHandler(advice.NewConcreteErrorHandler(errorconts.InitDataBusError, initDataBusError)).
	AddHandler(advice.NewConcreteErrorHandler(errorconts.StrategyExecuteError, strategyExecuteError)).
	AddHandler(advice.NewConcreteErrorHandler(errorconts.ActionExecuteError, ActionExecuteError)).
	Handle()

func initDataBusError(ctx context.Context, err error) *reqresp.SfcPassengerCallingOrderResp {
	return &reqresp.SfcPassengerCallingOrderResp{
		Errno:  errorconts.ErronInitDataBusError,
		Errmsg: errorconts.Msg[errorconts.ErronInitDataBusError],
	}
}

func strategyExecuteError(ctx context.Context, err error) *reqresp.SfcPassengerCallingOrderResp {
	return &reqresp.SfcPassengerCallingOrderResp{
		Errno:  errorconts.ErronStrategyExecuteError,
		Errmsg: errorconts.Msg[errorconts.ErronStrategyExecuteError],
	}
}

func ActionExecuteError(ctx context.Context, err error) *reqresp.SfcPassengerCallingOrderResp {
	return &reqresp.SfcPassengerCallingOrderResp{
		Errno:  errorconts.ErronActionExecuteError,
		Errmsg: errorconts.Msg[errorconts.ErronActionExecuteError],
	}
}

func defaultHandleError(ctx context.Context, err error) *reqresp.SfcPassengerCallingOrderResp {
	return &reqresp.SfcPassengerCallingOrderResp{}
}
