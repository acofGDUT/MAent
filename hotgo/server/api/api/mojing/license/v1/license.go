package v1

import "github.com/gogf/gf/v2/frame/g"

type MapRes struct {
	Result g.Map `json:"result"`
}

type StatusReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/license" method:"get" tags:"Mojing license" summary:"读取设备 License 状态"`
	DeviceID string `p:"device_id" v:"required"`
	Provider string `p:"provider"`
}
