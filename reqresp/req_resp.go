package reqresp

type SfcPassengerCallingOrderReq struct {
}

type SfcPassengerCallingOrderResp struct {
	Errno   int                           `json:"errno"`
	Errmsg  string                        `json:"errmsg"`
	Data    *SfcPassengerCallingOrderData `json:"data"`
	TraceId string                        `json:"trace_id"`
}

type SfcPassengerCallingOrderData struct {
}
