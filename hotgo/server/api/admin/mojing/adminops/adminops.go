package adminops

import "github.com/gogf/gf/v2/frame/g"

type MapRes struct {
	Result g.Map `json:"result"`
}

type OverviewReq struct {
	g.Meta `path:"/mojing/ops/overview" method:"get" tags:"Mojing admin ops" summary:"Mojing 运维总览"`
}

type DeviceTroubleshootingReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/troubleshooting" method:"get" tags:"Mojing admin ops" summary:"设备硬件链路排查视图"`
	DeviceID string `p:"device_id" v:"required"`
}

type AuditLogsReq struct {
	g.Meta     `path:"/mojing/ops/audits" method:"get" tags:"Mojing admin ops" summary:"硬件运维审计记录"`
	TargetType string `p:"target_type"`
	TargetID   string `p:"target_id"`
	TraceID    string `p:"trace_id"`
	Limit      int    `p:"limit"`
}

type RetryActivationReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/activation/retry" method:"post" tags:"Mojing admin ops" summary:"重试设备激活"`
	DeviceID string `p:"device_id" v:"required"`
	Reason   string `json:"reason" v:"required"`
	TraceID  string `json:"trace_id"`
}

type SetFirmwareLatestReq struct {
	g.Meta    `path:"/mojing/firmware/releases/{release_id}/setLatest" method:"post" tags:"Mojing admin ops" summary:"设置固件最新版"`
	ReleaseID string `p:"release_id" v:"required"`
	Reason    string `json:"reason" v:"required"`
	TraceID   string `json:"trace_id"`
}

type PublishFirmwareReleaseReq struct {
	g.Meta          `path:"/mojing/firmware/releases" method:"post" mime:"multipart/form-data" tags:"Mojing admin ops" summary:"上传并发布固件"`
	HardwareModel   string `json:"hardware_model" v:"required"`
	FirmwareChannel string `json:"firmware_channel" v:"required"`
	VersionCode     int    `json:"version_code" v:"required|min:1"`
	VersionName     string `json:"version_name" v:"required"`
	ReleaseNotes    string `json:"release_notes"`
	SetLatest       bool   `json:"set_latest"`
	Reason          string `json:"reason" v:"required"`
	TraceID         string `json:"trace_id"`
}

type RetryOTAReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/firmware/ota/retry" method:"post" tags:"Mojing admin ops" summary:"重试设备 OTA"`
	DeviceID string `p:"device_id" v:"required"`
	Reason   string `json:"reason" v:"required"`
	TraceID  string `json:"trace_id"`
}

type ReplayCommandReq struct {
	g.Meta    `path:"/mojing/devices/{device_id}/commands/{command_id}/replay" method:"post" tags:"Mojing admin ops" summary:"重放设备命令"`
	DeviceID  string `p:"device_id" v:"required"`
	CommandID string `p:"command_id" v:"required"`
	Reason    string `json:"reason" v:"required"`
	TraceID   string `json:"trace_id"`
}

type UnbindDeviceReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/unbind" method:"post" tags:"Mojing admin ops" summary:"Admin 解绑设备"`
	DeviceID string `p:"device_id" v:"required"`
	Reason   string `json:"reason" v:"required"`
	TraceID  string `json:"trace_id"`
}

type DisableDeviceReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/disable" method:"post" tags:"Mojing admin ops" summary:"禁用设备"`
	DeviceID string `p:"device_id" v:"required"`
	Reason   string `json:"reason" v:"required"`
	TraceID  string `json:"trace_id"`
}

type RetireDeviceReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/retire" method:"post" tags:"Mojing admin ops" summary:"退役设备"`
	DeviceID string `p:"device_id" v:"required"`
	Reason   string `json:"reason" v:"required"`
	TraceID  string `json:"trace_id"`
}

type RetryLicenseReq struct {
	g.Meta   `path:"/mojing/devices/{device_id}/licenses/{provider}/retry" method:"post" tags:"Mojing admin ops" summary:"重试设备 License"`
	DeviceID string `p:"device_id" v:"required"`
	Provider string `p:"provider" v:"required"`
	Reason   string `json:"reason" v:"required"`
	TraceID  string `json:"trace_id"`
}
