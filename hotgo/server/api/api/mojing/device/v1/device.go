package v1

import "github.com/gogf/gf/v2/frame/g"

type MapRes struct {
	Result g.Map `json:"result"`
}

type MyDevicesReq struct {
	g.Meta `path:"/mojing/devices/my" method:"get" tags:"Mojing device" summary:"我的魔镜"`
}

type CreatePairingSessionReq struct {
	g.Meta        `path:"/mojing/device-pairing/sessions" method:"post" tags:"Mojing device" summary:"创建设备配网会话"`
	DeviceHint    string `json:"device_hint"`
	OperationType string `json:"operation_type"`
	DeviceID      string `json:"device_id"`
}

type PairingSessionStatusReq struct {
	g.Meta           `path:"/mojing/device-pairing/sessions/{pairing_session_id}" method:"get" tags:"Mojing device" summary:"读取设备配网会话状态"`
	PairingSessionID string `p:"pairing_session_id" v:"required"`
}

type ConfirmPairingWiFiSentReq struct {
	g.Meta           `path:"/mojing/device-pairing/sessions/{pairing_session_id}/wifi-sent" method:"post" tags:"Mojing device" summary:"确认配网 WiFi 已下发到硬件"`
	PairingSessionID string `p:"pairing_session_id" v:"required"`
}

type CancelPairingSessionReq struct {
	g.Meta           `path:"/mojing/device-pairing/sessions/{pairing_session_id}/cancel" method:"post" tags:"Mojing device" summary:"取消设备配网会话"`
	PairingSessionID string `p:"pairing_session_id" v:"required"`
}

type BindDeviceReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/bind" method:"post" tags:"Mojing device" summary:"绑定设备"`
	DeviceID string `p:"device_id" v:"required"`
	Alias    string `json:"alias"`
}

type UnbindDeviceReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/bind" method:"delete" tags:"Mojing device" summary:"解绑设备"`
	DeviceID string `p:"device_id" v:"required"`
}

type SetDefaultDeviceReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/default" method:"post" tags:"Mojing device" summary:"设置默认设备"`
	DeviceID string `p:"device_id" v:"required"`
}

type DeviceSnapshotReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/snapshot" method:"get" tags:"Mojing device" summary:"读取设备快照"`
	DeviceID string `p:"device_id" v:"required"`
}

type CreateDeviceCommandReq struct {
	g.Meta    `path:"/mojing/devices/{device_id}/commands" method:"post" tags:"Mojing device" summary:"创建设备命令"`
	DeviceID  string `p:"device_id" v:"required"`
	CommandID string `json:"command_id" v:"required" dc:"调用方生成的单条命令唯一编号；重试必须复用"`
	Command   string `json:"command" v:"required"`
	Data      g.Map  `json:"data"`
}

type GetDeviceCommandReq struct {
	g.Meta    `path:"/mojing/devices/{device_id}/commands/{command_id}" method:"get" tags:"Mojing device" summary:"恢复或查看设备命令结果"`
	DeviceID  string `p:"device_id" v:"required"`
	CommandID string `p:"command_id" v:"required"`
}
