package v1

import "github.com/gogf/gf/v2/frame/g"

type MapRes struct {
	Result g.Map `json:"result"`
}

type LatestReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/firmware/latest" method:"get" tags:"Mojing firmware" summary:"读取设备可升级固件"`
	DeviceID string `p:"device_id" v:"required"`
}

type StartOTAReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/firmware/ota" method:"post" tags:"Mojing firmware" summary:"发起设备 OTA"`
	DeviceID string `p:"device_id" v:"required"`
	Source   string `json:"source"`
}
