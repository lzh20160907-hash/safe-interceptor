package databus

import (
	"context"
	"safe-interceptor/reqresp"
)

type SfcPassengerCallingOrderDataBus struct {
	BaseDataBus
	RawInput *reqresp.SfcPassengerCallingOrderReq
}

// NewSfcPassengerCallingOrderDataBus 获取数据总线实例
func NewSfcPassengerCallingOrderDataBus(ctx context.Context, req *reqresp.SfcPassengerCallingOrderReq) (*SfcPassengerCallingOrderDataBus, error) {
	dataBus := &SfcPassengerCallingOrderDataBus{
		RawInput: req,
	}

	err := DoDataBusInit(ctx, dataBus)
	if err != nil {
		return nil, err
	}

	return dataBus, nil
}
